# Valleyhaven 程序化自然素材与地表渲染技术说明

本文以素材效果更新提交 `4cb5545`（`feat: 重绘分层树冠、季节草甸与湖溪浅滩`）为主线，记录 Valleyhaven 如何在不引入任何外部美术资源的前提下，用纯代码生成接近 `docs/refs/` 参考图氛围的低多边形自然场景。

## 1. 这次提交改了什么

提交范围：15 个文件，`+688 / -729`，集中在三块：

| 模块 | 文件 | 关键变化 |
|---|---|---|
| 网格资产生成 | `internal/assets/foliage.go`（新增）、`meadow.go`（新增）、`meshgen.go` | 树冠改为分层的连续伞盖结构；地被拆成草簇 / 花丛 / 草穗；岩石、树干和分叉重新绘制 |
| 地图生成 | `internal/mapgen/ecology.go`（新增）、`shore.go`（新增）、`generate.go`、`color.go` | 新增水线距离场、成片地被、岸边碎石与高草、季节与林分混色、湖岸湾汊与溪流宽度扰动 |
| 渲染 | `internal/render/shaders.go`、`terrain.go`、`renderer.go` | 水体改为深度 + 岸距双驱动，加入短波纹与白水；地表细节、岩层、叶片细节和草被风动；水面网格只绘制湿单元 |

与最早一版「用多个切面球团 / 圆锥拼成树」的做法相比，这一版不是简单加面数，而是先改变**结构模型**：树冠变成有肩部、有锯齿边缘、有内卷阴影唇的分层伞盖；地被从零散彩色点变成成片漂移；岸线、浅水、风动和季节变化共享同一套世界空间数据。

## 2. 分层与数据流

```text
Params(Seed/Season/...)
        │
        ▼
internal/mapgen  ── 纯 Go、确定性 ──────────────────────────────┐
  heights / slope / moisture / forest / rim / lake             │
  bankDistance（到水线的有符号距离场）                          │
  ├─ placeProps：树木 / 灌木 / 岩石 / 地被 / 岸边装饰           │
  ├─ renderAlbedo：3072² RGBA（RGB=地表色，A=草甸细节遮罩）      │
  └─ renderWaterMap：1024² RGBA（R=深度 G=岸距 B=湖区）          │
                                                                ▼
internal/assets  ── 程序化网格与 40B 顶点打包 ──────────────► render3d
  BroadleafVariants / ConiferVariants / BushVariants           实例化
  RockVariants / GrassTuftMesh / FlowerMesh / StalkMesh         │
                                                                ▼
internal/render  ── WGSL 管线 ────────────────────────────────┐
  terrainWGSL：贴图 + 草叶笔触 + 崖壁岩层 + 光照/雾            │
  waterWGSL：深浅渐变 + 短波纹 + 高光 + 岸线泡沫 + 白水         │
  propsWGSL：实例着色 + 叶片明暗/斑点 + 地被风动                │
```

关键原则：

- `internal/mapgen` 不依赖 NSGo，同一组参数产生完全相同的自然物分布和贴图。
- `internal/assets` 只负责几何与顶点色，不读取地图状态。
- `internal/render` 把地图、网格和实例 buffer 接上 GPU；着色器只做表现，不回头修改生成数据。

## 3. 程序化网格：分层树冠

### 3.1 顶点格式与材质约定

所有自然物共用 `PropVertexLayout()`：

- 步长 40 字节：位置 `vec3`（12B）、法线 `vec3`（12B）、线性 RGBA 顶点色（16B）。
- 顶点色的 **rgb 是烘焙好明暗的基色**，**alpha 是实例染色的权重**：
  - `alpha = 1`：叶片、花瓣、整株草本，使用实例颜色着色；
  - `alpha = 0`：树干、枝杈、花茎等，保持固定木质/茎叶色，不参与实例染色。
  - 例外：院落批次不做实例染色，用 alpha 保存材质标签和茅草坐标（`0.10` 石、`0.20` 木、`0.28` 灰泥、`0.36` 深色门窗/室内、`0.4375` 绳、`0.46875` 脊草；`> 0.5` 为茅草，按 `0.75 ± 0.05 × 局部横向米数` 编码，范围 `[0.5, 1]`，见「围栏院子与小屋」）。0.1.8 的灰泥只用于 C 方案墙面/山墙，保留深木柱梁门窗框、冷灰石基与茅草编码；院落材质分支只在 `in.yard > 0.5` 内按上述区间绘制。
- 所有调色板先经 sRGB → 线性转换，避免在着色阶段直接混合 sRGB 造成暗部脏灰。

### 3.2 `spray`：一片连续伞盖

`foliage.go` 的核心不是球体，而是一个以扇区拼出的「叶冠伞盖」：

1. **粗内部 + 细轮廓**：顶部一个顶点、底部一个顶点 + 每个扇区一个肩部顶点，内部只保留少量大三角形；轮廓的锯齿由每个扇区下的 `teeth = 6` 个齿形顶点构成。
2. **锯齿边缘**：每个齿按 `{0, .84, .46, 1, .39, .75}` 的外伸/下垂模式生成，叠加随机抖动，形成不规则的裂叶剪影，无需 alpha 贴图。
3. **内卷唇边**：每个齿下方额外放一个向心、下垂并变暗（`0.57×`）的「唇」顶点，让上层叶盖在下层上投出一条窄暗线，模拟叶层之间的遮蔽。
4. **顶部受光**：顶点色和法线随高度/外伸抬升变亮，底面压暗到 `0.38×`；扇区方向和相位随机，避免树冠看起来是规则圆锥。
5. **针叶差异**：针叶树 `shoulder` 从 `0.76` 降到 `0.49`，齿更尖更长（`extent/drop = 0.32/0.36`），形成松树的分层伞裙。

### 3.3 阔叶树：分叉 + 侧冠 + 多层主冠

`BroadleafVariants()` 生成 4 种规格（`height/width/forks/tiers`）：

```text
{4.65, 1.28, 3, 3}   {5.15, 1.09, 3, 3}
{4.10, 1.36, 4, 2}   {4.55, 1.19, 3, 2}
```

- 树干 `appendTrunk` 底端外扩成根颈，每个侧面用奇偶交替的 `root` 系数和哈希明暗做出根瘤/树皮感。
- 主干向上分叉（`appendLimb` 生成带角度的锥形棱柱），每个分叉末端挂一片**侧冠**，形成低于顶冠的侧枝树冠。
- 主冠由 `tiers = 2~3` 层 `spray` 叠加，越靠上越亮、半径越小；两层树冠则压低头部并加宽成偏向一侧的低矮宽冠。
- 每个变体由固定种子的 `mapgenRand` 生成，保证每次编译/运行一致。

### 3.4 针叶树与灌木

- 针叶树：4 个变体（9.8 / 11.2 / 8.6 / 10.4m 高，不同冠幅与 4–5 层数），5 层 `spray` 从下到上逐渐缩窄、变亮，顶部为尖顶；`sectors = 10 - j` 减少上层扇区，轮廓更干净。
- 灌木：2 个变体，3 个低矮错位叶团 + 1 个较亮顶团，扇区数 6~8；几何尺寸放大 1.5 倍形成可读的中层团块。

### 3.5 岩石、草簇、花丛、草穗

- **岩石**：细分 1 的二十面体球（42 顶点 / 80 面）放大到轴向椭球后，用每个变体 5 个切面半空间（`rockPlane`，两轮投影）把超出平面的顶点压平，形成宽大的共面凿面与硬朗折线轮廓；底面压平并沉入地面。逐三角面法线 + 顶点明暗（冷灰石色，顶面受光、底部潮湿压暗）。`propsWGSL` 的 `stone` 分支再叠加局部坐标的矿物斑块、细颗粒、层理缝与低处苔藓；深浅雪季再覆雪帽。
- **草簇**（`GrassTuftMesh`）：13 片草叶，每片用底宽、中宽、尖点 5 个共享顶点折出弯曲；根部向外张开，即使正俯视也有占位。由于渲染管线 `CullMode: None`，单面叶片双面可见。
- **花丛**（`FlowerMesh`）：4 朵雏菊，花茎用 `appendLimb`（alpha 0 固定绿色），花盘金黄色固定，花瓣白色带 alpha 1 由实例色决定整片花丛颜色。
- **草穗**（`StalkMesh`）：4 根细杆，每根切成两段受光渐变，顶端有十字交叉的麦穗片。

## 4. 季节色与林分混色

`ecology.go` 中 `foliageColor(r, season, grove)` 决定阔叶树颜色：

- `grove` 是该位置低频噪声（`valueNoise(x*0.12, z*0.12)`），同一片树林共享一部分物候。
- 取 `x = rng*0.69 + grove*0.31`，再按季节阈值分到不同色段：
  - 盛夏：几乎全为饱和绿；
  - 初秋：绿 / 金黄 / 橙红混合；
  - 深秋：橙红比例显著提高；
  - 春季：清亮黄绿为主（~70%），夹着成片的粉白花冠（~15%），以及嫩黄绿树梢（~15%）。
- 同一路径上的树不会突变：每棵树仍有 69% 的独立随机，因此林缘是渐变过渡。
- 针叶树使用独立的 5 色冷绿调色板，春季略提亮，其余季节保持稳定对比色。

地表草甸的 `cDry/cLight/cMid/cLush/cDeep` 也按 `Season` 切换：春季清亮偏黄绿，盛夏更浓绿，深秋偏暖黄褐，与树冠和草被颜色同步。

春季的地被还会额外变化：草簇调色板换成更嫩的黄绿；花斑内花丛概率由 46% 提升到 68%（基准 3.2%），并改用粉 / 白 / 鹅黄 / 淡紫 / 浅蓝的春季花色调色板；干草穗概率从 5.5% 降到 2.2%；岸边高草同步换成新绿色板。冬季 `coverFactor` 仍为初冬 0.56 / 深冬 0.20，且无花。

## 5. 水线与地表生态

### 5.1 `bankDistance`：到水线的距离场

`shore.go` 不再用「太低就是沙地」这种会被远处低平草甸误判的规则，而是构建真正的水线距离：

1. 对高度网格每条边，检测 `Heights[i] - WaterSurface[i]` 符号变化。
2. 按线性插值算出水线在边上的具体位置，给两端种子点写入对应的分数距离（`t*cellSize` / `(1-t)*cellSize`）。
3. 正向、反向各做一遍 chamfer 扫描：只允许沿四邻域和四对角（`√2`）传播，得到近似欧氏距离（米）。
4. 远处未触及的格子保持初始值 6m，保证低平但远离水的草甸不会被判成沙滩。

同一张 `bankDistance` 同时被四处消费：

- **沙岸与草地遮罩**：`sand = 1 - smoothstep(0.64, 1.98, distance + 噪声)`，写入 albedo RGB 并令 `A = meadow*(1-rock)`。
- **水体贴图**：`shore = 1 - smoothstep(0.25, 2.6, distance)` 写入 G 通道。
- **植被避让**：树、灌木、岩石、地被按不同安全距离过滤，避免长在水里或贴岸穿模。阔叶树高约 7.4–9.2m、冠径约 4.5–5.6m，针叶树高约 9.8–11.2m，灌木与草丛/花丛成片分布；布点网格固定，`ForestDensity` 线性调节树/灌木数量（默认 0.50×，seed 427 约 2000 棵树）。
- **岸边装饰**：`dressBanks()` 在岸距 0.65m 内生成碎石或高草，打破水线单调。

### 5.2 湖岸、溪流与浅滩

- 湖盆不再直接替换为圆形碗，而是在原湖盆掩码内叠加 fbm 扰动 `bank = dl + (inlet-0.47)*0.52 + 0.092*dx*dz`，把规则圆湖切成带湾汊的岸线。
- 溪流宽度由 `valueNoise(x*0.22, z*0.22)` 调制，产生宽窄起伏。
- 岸边装饰使用独立随机流（`seed ^ 0x7127`），不受高山岩石数量预算影响；石群首块放大 2.3 倍、高位放大 1.4 倍，其余碎石 0.18~0.43m；无石处生成高草，尺度 1.15~2.3。
- 水面网格 `waterPlaneMesh` 只包含至少有一个湿角的单元，并复用与地形一致的对角线剖分（`a,b,c / c,b,d`），既贴合斜坡溪床，也避免远景山脚下露出水平水面片。

### 5.3 地被与树木布点

- **地被成片**：`placeGroundCover` 以 0.88m 抖动网格采样；低频 `fbm(x*0.13, z*0.13)` 漂移场决定成片草丛密度，每簇 2–10 株散开；花丛由独立的低频花斑场决定（基准 1.2% + 花斑内最高约 62%，春季 1.6% + 86%），每簇 8–20 株，并由低频 `hue` 噪声选择同一色系调色板分组（春：奶油/粉/黄橙/紫蓝），相邻花簇同色系成片；草穗随草丛漂移带出现；林下减弱、林窗空地（`clearingField`）增强，避开水面与陡坡。
- **灌木沿林缘成带**：`placeProps` 以 `Forest` 场的空间梯度识别林缘，林缘过渡带权重 0.85 + 林内厚丛 0.30，叠加 `thicket` 噪声成团，开阔草地只保留少量零星灌木（基础 4% × 密度）。
- **树成林且有林窗**：阔叶树在抖动网格上采样，概率同时受森林掩码、水分、坡度、谷底开阔度、树线、`grove` 低频噪声和高度影响；另用共享的低频 `clearingField`（阈值 0.58–0.84）把谷底划出较大林窗/草甸空地（阔叶 80% 减量、针叶 50%、灌木 55%），空地保留点状草花。针叶树按 `stand` 噪声和山脊权重混入阔叶林。
- **岩石更克制**：高山脊概率从 0.16 降到 0.09，实例色收敛到冷灰 `0.52~0.68`（岸边石 `0x8e948c` 等），不再泛白泛粉，也不像均匀撒点。

### 5.4 近景自然素材 LOD0（约 4× 面数）
- **重绘式 LOD0**：`internal/assets` 为树冠新增 `sprayCloud`（中心主伞盖 + 3 团偏移、略低、略小的圆润叶簇），保留 LOD1 的原始 `spray` 不动。`BroadleafDetailedVariants` 保持四种树规格与高度/宽度包络：阔叶 **4,548–5,380 面**（原 1,194–1,402，约 3.8–4.0×），每层主冠/侧枝由 4 团重叠叶簇构成（6 齿宽边，不加密锯齿）。`ConiferDetailedVariants` 约 **4,188 面**（原 1,068，3.9×），每层由 4 团针叶簇叠成更蓬松的层裙。`BushDetailedVariants` 为 **2,704 面**（原 676，4.0×）。`RockDetailedVariants` 改用细分 2 的二十面体 **320 面**（原 80，4×）。
- **草花 LOD0**：`GrassTuftDetailedMesh` 由 22 片弯曲三段收尖叶片组成，**154 面**（原 39，3.95×）；`FlowerDetailedMesh` 每朵含 3 段弯曲花茎、2 片小叶、10 边穹顶花心、8 瓣外花瓣与 6 瓣短内花瓣，4 朵共 **384 面**（原 96，4.0×）。草穗保持 LOD1。
- **小屋院子/围栏 LOD0**：`AppendYardDetailed` 在相同 `Structure.Poly`/屋顶包络内生成约 2.5× 面数。0.1.7 基线同村 5 院为 42,603→160,088 三角（单院 10,227→38,619）；0.1.8 减少不可见细分后为 32,988→83,676（单院 7,995→20,164，LOD1 −21.8%、LOD0 −47.7%）：石基错缝 2×2（4 行×约 2× 石块）、竖板墙 2× 板数并加中段受光渐变、山墙 2× 板条×上下两段；茅草 LOD1 56 束/侧、LOD0 168 束 + 3 缕檐须 + 24/96 屋顶草簇、屋脊 7/16 段与 4/4 组绳结、屋面草带 72/216 步、侧棚 40/112 列 + 12/48 折草簇、门窗百叶/花箱/更多门板、门廊长凳/花槽加密。围栏 `FenceStyle` 默认浅木单根略粗横梁（LOD1 1.56m、LOD0 0.86m 柱距；主院 32/60→26/46 根柱），LOD0 加石墩、小顶帽、交错斜撑与门闩，木门 7/14 板；旧 `FenceOriginal` 保留 1.24/0.66m 与双/三横栏供评审对照。`internal/render` 以 `selectBuildingLOD`（进入/退出 95/72 px，按院中最大 hut 投影宽度）整院切换：`uploadBuildingResources` 先建 LOD1 院落，`updateBuildingLOD` 仅在近景院子集合变化时重建世界空间 yard batch（近院 `AppendYardDetailed`、远院 `AppendYard`），建筑阴影和自然物实例不动，日志 `building lod updated: lod0 yards=… fence_post_shadows=… rebuild_ms=…`。农田围栏跟随同一 `FenceStyle` 默认 LOD1。
- **选择规则**：`internal/render/lod.go` 以屏幕投影高度选择：`pixels = span / dist(cam.Pos, prop) * viewH / (2*tan(camFOV/2))`；进入/退出阈值树 260/195 px、灌木 36/25 px、岩石 32/22 px、草簇 15/10 px、花丛 13/9 px、小屋院 95/72 px，滞回避免闪烁。默认全景只少量前景自然物进入 LOD0，拉近后近景植被与院落切换高模。
- **资源与切换**：`propLayouts` 在原 LOD1 网格与草簇/花丛/草穗之后追加 LOD0 网格槽；`uploadInstances` 初始全部走 LOD1。`Draw` 每帧调用 `updateNaturalLOD`，选择变化时只重建自然物实例槽（树/灌木/岩石/草/花按变体分桶），草穗与阴影 buffer 不动；日志 `natural lod updated: lod0 trees=… bushes=… rocks=… grass=… flowers=…`。不改变 mapgen/GeometryKey/站点缓存。

### 5.5 谷内起伏：小山头、小山坡与阶地断崖

- **不是整体抬高，而是控制低矮地形数量**：`Params.ValleyRelief`（滑杆「地形起伏」，`0.2..1.6`，默认 `1.0`）只调节谷底小丘/阶地的覆盖密度；原有低频缓坡地面项保持不变，所有起伏都限制在谷底内部，避开湖岸、河床、山麓与山口。
- **两层阈值切出台地与短崖**：`ridges.go:valleyLandform` 用 `fbm(u*8.5, v*8.5)` 采样候选起伏场，`threshold = 0.71 - 0.14*relief`，低阈值露出更多小山头；`lower` 和 `upper` 两次 `smoothstep` 形成低台地与高台地两级阶地，噪声边缘宽度仅约 0.03，换算到高度网格上是 1–2 格宽的陡坎，albedo 的坡度岩层着色会把边缘画成浅灰岩带，台顶仍覆盖草地/树木。
- **单座高度有限**：高度幅度由独立低频噪声取 `0.9–2.85m`，再乘两级阶地（`0.58*lower + 0.42*upper`），最高约为 2.9m 左右的小丘/断崖，远低于 `MountainHeight` 山体；坡度过滤会让树/灌木/草丛自然避开陡坎或只长在台顶与缓坡，布点仍完全确定。
- **性能**：起伏局部化后 `GenerateFromBase` 的脏瓦片签名能复用未受影响的贴图瓦片（修改起伏实测可复用约 22/64 块瓦片），并已纳入 `GeometryKey` 与手绘站点清理规则（改变地形起伏会清空手绘建筑/农田）。

## 6. 贴图与 WGSL 着色

### 6.1 Albedo 贴图（当前全量 3072×3072，预览 1024×1024，sRGB，mipmap）

`renderAlbedo` 分为三个阶段：

1. 并行逐像素绘制草甸、水下、沙岸、岩层、雪顶；草甸用五个色阶按水分与多频噪声混合，并叠加斜向短笔触。
2. 玩家铺设的农田覆盖层：按 `Structures` 中农田结构的平滑 `Poly` 裁剪，逐像素盖印麦浪条纹、垄沟与边缘羽化（初始地图不预生成任何田地或道路，均由后续人工建造）。
3. 烘焙草簇接触阴影的柔和暗部，方向统一使用 `SunDir`；树木、灌木与岩石的投影由 GPU 动态软阴影实时绘制。

**Alpha 通道**不再是占位，而是 `meadow * (1-rockAmt)` 的细节遮罩，供 `terrainWGSL` 叠加细草笔触。

### 6.2 terrainWGSL：细节与岩层

- 基础：贴图采样 × 多频世界噪声（细草 / 微噪）+ 大尺度冷暖漂移。
- 细草：用 `grassUV = (x*14+y*4, y*5-x*1.5)` 的噪声生成细碎短线，按 `fwidth` 在远处平滑淡出，避免远景观感闪烁；只作用于 `texel.a` 标记的草甸。
- 崖壁：在陡坡法线区叠加 `(x+y*0.63, y)` 的纵向噪声与水平条带 `fract(y*0.66 + ...)`，形成延续到坡面的岩层缝隙，避免平面贴图被拉成竖条。
- 末尾统一走 `stylized_light`（暖色主光 + 半球环境光）和 `sky_distance_fog`。

- **近景草叶抗锯齿细节**：草地遮罩区域使用随低频噪声缓慢转向的**单方向**各向异性世界空间草叶笔触（`across*17 / along*2.25` 的拉伸值噪声，叠加低频遮罩的稀疏第二方向，不再用两条固定方向正弦形成格纹），按 `fwidth(bladeUV)` 在远处淡出；控制高频 `micro` 噪声并随 `fwidth` 淡出，避免最大放大时的颗粒感。叶片明暗改用较低频的柔和色斑与更浅的 dabs 对比。

### 6.3 waterWGSL：浅滩、波纹与白水

水体贴图 `WaterMap` 的通道约定：

- `R`：深度归一化 `clamp01((WaterAt - height)/1.35)`；
- `G`：岸距接近度 `1 - smoothstep(0.25, 2.6, bankDistance)`；
- `B`：湖泊权重（1 = 湖，0 = 溪）。
- `A`：255。

着色逻辑：

1. `water = 0.5*depth + 0.5*(1-shore)`：同时考虑水深和离岸距离，让陡峭溪床与平坦湖底都有一致宽度的浅水带。
2. 浅水偏青绿，深水按 `B` 在湖池深青蓝之间混合；极浅处再混入明亮的浅滩绿。
3. 沿 `(0.81,0.59)` 风向轴拉伸的二维噪声产生短波纹和断续高光，叠 `fresnel` 反射天光。
4. 岸线泡沫由深度等值线与 `chop` 噪声相乘，只沿水陆交界出现。
5. 白水由实际网格法线与 `scene.misc`（时间、水位、上游方向）驱动：`rapid` 按面朝上程度识别急流，`along/across` 让白沫条纹沿水流方向运动；水面网格斜率参与了真实急流判断。

### 6.4 propsWGSL：实例色、叶片细节、风动

- 顶点阶段：
  - `color = in.color.rgb * mix(1, inst_color, in.color.a)` —— 树干 alpha 0 保持木色，叶片/花瓣/草叶 alpha 1 继承实例色；
  - `custom.y > 0.5` 时按 `sin(1.75*time + dot(instance_xz, windDir))` 推动顶点，位移随 `pos.y²` 增长（根部不动、梢部摆动），只作用于草簇 / 花丛 / 草穗；
  - 麦田 `custom.y=0.25`（`<0.5`）走独立的稀疏慢摆分支：每个麦丛按自身位置哈希相位与方向，极慢的 `0.19/0.31/0.43` 节奏叠加稀有度门控，多数麦丛静止、少数麦丛各自轻摆，不形成整片同步波浪；
  - 法线用模型矩阵变换，参与统一光照。
- 片元阶段：
  - `leaf = color.a * custom.x`：只有树冠和灌木进入叶片路径；
  - 叶片明暗按 `dot(n, sun)` 从冷蓝紫底部过渡到暖亮顶部，叠加局部坐标 `(x,z,y)` 的 `value_noise2` 斑块与点状 `dabs` 颜料，并加一层暖色 `rim`；
  - 岩石、木头不进入叶片路径，只走 `stylized_light`；
  - 所有实例最终加距离雾。

## 7. 渲染管线接线

`internal/render/renderer.go` 为每个网格槽位上传独立顶点/索引 buffer，并用 `render3d.InstanceBuffer` 批量绘制：

- 槽位顺序：4 阔叶、2 针叶、2 灌木、4 岩石、草簇、花丛、草穗。
- 每个实例写入 `transform + instance color + material(vec4)`；
  - `material.x = 1`：树冠与灌木（使用叶片着色）；
  - `material.y = 1`：草簇、花丛、草穗（使用风动）；
  - `material.z = 1`：岩石与建筑等可积雪表面；
  - `material.w = 1`：院落网格，使用茅草、木材和石基的表面细节。
- 变体选择使用位置哈希 `pickVariantHash(x,z)`（岩石用摆放时记录的 `Variant`），同一位置每次重建稳定。
- 所有 props 管线 `CullMode: None`，配合单面草叶和叶片，不需要额外双面 pass。

### 7.1 季节切换交叉淡入

切换季节时不再直接替换 GPU 资源，而是保留旧地图资源并做 750ms 交叉淡入：

- `renderer.BeginTransition()` 标记下一次地图 revision 上传时保留当前资源；
- `Draw(..., fade)` 收到 `fade < 1` 时，把旧地图画到离屏 RenderTarget A、新地图画到 B（两者各自带深度缓冲），第三个 pass 用全屏三角形着色器采样 A/B 并按 `mix(old, new, scene.fade.x)` 输出到窗口；
- `scene.fade.x` 由应用按 `smoothstep(t)` 推进（0 → 1），到 1 后关闭旧地图资源和离屏目标；
- 应用在切换完成时输出日志：`season switch early-autumn -> spring: generate=... transition=... total=...`（包含生成、过渡和整次切换耗时），中断时追加 `(interrupted)`。

## 8. 确定性与回归测试

- `internal/assets`：`TestProceduralMeshesAreValidAndDeterministic` 对 7 类网格检查非空、索引范围、三角形列表、顶点分量有限，以及两次生成打包字节完全一致。
- `internal/mapgen`：
  - `TestBankDistanceFollowsWaterline` 用单个湿顶点检查边上分数距离精度与远处草甸不被误判为沙滩；
  - `TestGroundCoverHasAllKinds` 检查草簇/花丛/草穗三类均存在；
  - 树木生成检查排除水面与 1.3m 岸线安全区。
- `internal/render`：
  - `TestWaterMeshFollowsLocalSurface` 检查单个湿顶点影响的 4 个单元恰好生成 9 顶点 / 24 索引，且顶点位置严格跟随局部水面高度和 UV 映射。
- 截图：`docs/screenshots/` 只保留 6 张精选主图（初秋 `valley.webp`、全景、深秋、草屋、围栏麦田、手绘组合）；其余地形/季节/时刻/近景/预览截图由 `scripts/shots.sh` 按需渲染到 `.gitignore` 忽略的 `.shots/`，不提交大文件。

## 9. 这版为什么比早期多边形素材更像参考图

1. **用轮廓结构代替堆球**：早期树冠靠多个切面球团堆叠，轮廓是若干圆弧凸包；新 `spray` 用肩部 + 锯齿齿形 + 内卷阴影唇，一次生成一层完整的「伞盖」，既有低多边形折面，又有参考图里层叠树冠的细碎边缘。
2. **层次在几何里，不在贴图里**：叶层之间的暗线来自真实几何唇边和顶点色/法线，不依赖透明贴图或后处理，远景也不会出现 alpha 测试锯齿。
3. **生态规则统一在距离场**：沙岸、浅水、植被避让、岸边碎石高草都读同一张 `bankDistance`，所以岸线过渡、浅滩宽度和植物分布自然一致，不再是各自拍脑袋的阈值。
4. **水体同时看深度和离岸距离**：溪流窄陡、湖面宽平，单一深度阈值无法两边都好看；双驱动混合后溪床和湖岸都有稳定的浅水渐变，再叠加短波纹和真实网格斜率驱动的白水。
5. **颜色分两层控制**：实例色负责种群差异（季节、林分、单株随机），顶点色负责几何内置的光照/叶片斑点和唇边压暗，着色器只补局部颜料噪声与轮廓光，因此保留手绘低多边形的体积感。
6. **克制的地被密度与同色成片**：地被先按 fbm 成片、再按簇散开，花丛/草穗只占少量比例且整簇同色，避免满屏孤立彩点；高草与花穗加入轻微风动后，静态截图和动态画面都更接近参考图的自然松弛感。

## 10. 冬季两档（初冬 / 深冬）

冬季作为第 5、6 档季节追加在 `mapgen.SeasonEarlyWinter` / `SeasonDeepWinter`，不改变原有 1–4 的数值与随机调用顺序，既有季节画面与测试保持稳定。

### 10.1 生成层

- **地表**：`color.go` 为两档冬季单独设置草甸、沙岸、水底、岩石与雪色板。初冬采用冷灰绿霜地，叠加低频 `valueNoise` 霜斑与更高的雪覆盖（雪线降至 `MountainHeight*0.50`，`rim` 门槛降低）；深冬直接以蓝白积雪作为草甸基色，叠加风积雪纹、雪窝暗部与细粒闪光，并关闭草叶细节遮罩（`detail = 0`），避免雪地上出现草笔触。两档冬季的雪线坡度衰减更弱（`slopeCut` 0.72 / 0.80），让陡崖露出冷色岩层。
- **阴影**：`paintSoftShadow` 改为接收阴影色调参数；夏季/秋季沿用原绿叶暗部 `(52,78,48)`，初冬用冷灰蓝 `(58,72,84)`，深冬用蓝灰 `(92,122,170)`，使雪地上的树影、灌木影与岩石影保持冷色。
- **植被与地被**：`foliageColor` 初冬改为冷灰绿、枯草褐与暗锈三段；深冬约 80% 阔叶树冠为雪白/冰蓝白，20% 保留铜褐色残叶；针叶树冬季换为偏冷偏暗的松绿。灌木、草簇、草穗、岸边高草与芦苇同步换色；冬季无花，地被成片概率在初冬降为 0.56、深冬降为 0.20，深冬以枯草穗为主（概率 0.34）。

### 10.2 渲染层

- **场景 uniform**：`mapResources` 记录地图季节；`writeScene` 将季节写入 `scene.fade.y`（`fade.x` 仍为切换进度），并按季节设置主光颜色/强度、环境光颜色/强度、天空雾色与雾率：初冬偏冷柔光，深冬冷白天光 + 更强的蓝调环境光与冷雾。
- **地形着色**：`terrainWGSL` 在深冬叠加风向波纹与高频微闪（随 `fwidth` 在远处淡出）；初冬与深冬的地表细节主要由 albedo 贴图承担。
- **水面着色**：`waterWGSL` 读取 `scene.fade.y`。初冬（5）将水体去饱和并偏冷蓝，压低高光强度，并按岸距/水深从岸线混入浅色薄冰；深冬（6）输出分层冻结冰面：`fwidth` 窄化裂纹线，深浅蓝冰色随水深与近岸程度渐变；角状冰裂来自两层抖动 Voronoi 边缘（`voronoi_edge`），按低频区域遮罩只保留部分主裂纹与岸边/应力区次裂纹，并叠裂纹边缘浅色霜晕；风吹雪沿主风向轴拉伸、靠岸堆积并带细碎雪粒羽化边缘，透明度随雪深变化。冰面仅保留菲涅尔天光，不再播放波纹/白水。
- **自然物着色**：`propsWGSL` 的 `PropOut` 增加 `stone` 标记（来自实例 `material.z`，自然物中仅岩石为 1）。初冬树冠在上表面叠加轻微雾凇（高海拔更强）；深冬叶片上表面按法线积雪，铜色残叶根据 `r-b` 暖度抵抗积雪；岩石上表面覆盖雪帽，树干与木色保持原样。

### 10.3 界面与测试

- 季节面板新增 `season-early-winter` / `season-deep-winter`，中英文文案分别为「初冬 / Early Winter」「深冬 / Deep Winter」，`ui` 新增 `LeafEarlyWinter` / `LeafWinter` 叶片徽章；`VALLEYHAVEN_SEASON=5/6` 与 `seasonName` 日志名 `early-winter` / `deep-winter` 同步。
- `mapgen` 新增冬季回归测试：两档季节归一化、确定性、无野花、地被递减、深冬积雪树冠占比、地表亮度显著高于秋季；`app` 新增菜单选择两档冬季与环境变量覆盖测试；初冬/深冬/冰湖近景截图通过 `scripts/shots.sh early-winter deep-winter frozen-lake` 生成到 `.shots/`（seed 427）。

## 11. 日夜循环与动态阴影

- **时间状态（`internal/app`）**：`Valleyhaven` 持有 `timeOfDay`（0..1，0 午夜、0.25 日出、0.5 正午、0.75 日落）与 120 秒一昼夜的推进；`stepLoop` 在播放状态按 `dt` 推进，只有显示的分钟变化才触发 HUD 刷新信号。环境变量 `VALLEYHAVEN_TIME`（`0..1` 或 `HH:MM`）与 `VALLEYHAVEN_TIME_PLAY=0` 便于复现截图。
- **顶栏开关**：`timeToggle` 位于季节按钮旁，显示当前日/月图标、`HH:MM` 时刻与播放/暂停状态图标；点击调用 `toggleTimePlay`，暂停时按钮以铜金边框/底色高亮并输出 `time flow: playing=... time=...` 日志。窗口较窄时与季节按钮一起收成图标，统计栏名称阈值同步提高，避免标题栏溢出。
- **光照模型（`internal/render/lighting.go`）**：`LightingAt(tod, season)` 是纯函数，按太阳高度角在夜晚/晨昏/白昼权重间插值：
  - 太阳角度 `a = (tod-0.25)*2π`，方向 `(cos a, 0.92 sin a, -0.58 sin a)`：东（+X）升、北侧高空、西（-X）落；夜间取 `a+π` 的月亮方向。
  - 太阳低于地平线后直接光淡出，月光再渐入，中间留出只靠暖色/冷色环境光与天空色的晨昏过渡。
  - 每日/晨昏/夜晚三段分别给出环境光色、天空雾色、清屏色与主光；日落日出为暖橙/粉红低角度光，夜晚为深蓝天空与蓝调月光。季节底色沿用四季/初冬/深冬参数，再做时间加权。
  - 阴影色随时间在三段间混合：白天为季节阴影色（秋绿、冬蓝），晨昏偏紫，夜晚压暗成海军蓝；`ShadowOpacity` 随直射光强弱变化，主光贴地平线时仅保留根部接触阴影。
- **动态阴影（`shadowWGSL`）**：高树、灌木与岩石不再把方向投影烘焙进 albedo（仅草簇保留很小的接触印）。`uploadMap` 为每个树/灌木/岩石创建一个实例化阴影记录：模型矩阵存根部位置，`custom = (castHeight, radialSize, strength, majorLength)`；树影跟随 `treeInstanceScale` 的实际宽高，尺寸覆盖整块岩石根部，强度：树 0.22、灌木 0.17、岩石 0.24、每间小屋 0.44；片元加宽并加强根部接触椭圆（`contactR = rad*1.02`、`baseAmt *1.32`），拉伸投影约 `*1.42`，让树/灌木/岩石各自坐进地面。顶点着色器按当前 `scene.sun_dir` 的水平方向与高度计算投影长度（`height * horiz / max(sun.y, 0.24)`），把单位 quad 沿阴影方向拉伸并覆盖根部；片元着色器叠加拉长的伞盖椭圆投影与根部接触椭圆，用世界坐标噪声轻微打散边缘，输出 alpha 混合的 `scene.extra.rgb`。管线深度测试 `LessEqual`、不写深度，绘制顺序在地形/水面之后、自然物之前，因此会落在地表与水面/冰面上。
- **统一环境光**：`scene.ambient.rgb` 改为直接存放“颜色 × 强度”的有效线性向量（`ambient.a = 1`）；新增 `scene.extra = (shadowTint rgb, shadowOpacity)`，`sceneUniformSize` 112。`waterWGSL` 用水体环境项 `(ambient*0.85 + key*0.62)` 对水/冰乘色并反射当前天空；`propsWGSL` 的叶片分支改用与地形相同的主光 + 半球环境光（并保留叶面细节、霜雪与暖色边缘光），夜晚叶片、树干、岩石与地表一起变暗偏蓝。
- **测试与截图**：`internal/render/lighting_test.go` 验证太阳/月亮方向、晨昏暖色、夜间亮度/天空/阴影衰减、时钟格式化与解析；`app_test.go` 覆盖 1.2 秒推进量、顶栏暂停/恢复与 `VALLEYHAVEN_TIME(_PLAY)`；正午/日落/夜晚截图通过 `scripts/shots.sh noon sunset night` 生成到 `.shots/`（seed 427 深秋 12:00 / 17:30 / 22:00）；全集 32 项测试通过。

## 12. 交互式调参性能优化（滑杆拖拽）

### 12.1 耗时剖析

一次完整 `Generate` 的实测拆分（默认种子，10 核 Mac，`go test` 计时）：

| 阶段 | 普通季节 | 深冬 |
|---|---|---|
| 地形场 `buildLandform` | 37 ms | 21 ms |
| 岸距 `buildBankDistance` | 2.3 ms | 2.0 ms |
| 自然物布点 `placeProps` | 49 ms | 19 ms |
| 地表贴图 `renderAlbedo`（3072² 原始实测；算法优化后全量约 0.33–0.35s） | **386 ms** | **472 ms** |
| 水体贴图 `renderWaterMap`（1024²） | 21 ms | 20 ms |
| 合计 | ~496 ms | ~535 ms |

`Renderer.uploadMap` 在软件光栅器下另需 ~0.13–0.17 s（重建地形/水面网格、上传 37 MB 3072² albedo 与 mipmap、重建 12 个实例 buffer 和阴影 buffer）。此前滑杆 `OnCommit` 直接同步调用 `regenerate()`：每次松手甚至单击滑轨都阻塞主线程 ~0.6–0.7 s，外观上就是“全部重新生成”。

### 12.2 优化方案

1. **预览/全量两级地表精度（`mapgen.Detail`）**
   - `Map` 新增 `AlbedoRes` / `WaterMapRes` 与 `AlbedoResolution()` / `WaterMapResolution()`；`Generate`=全量 3072/1024，`GeneratePreview`=1024/512。同一套 `generate(params, detail, cancelled)`，地形高度、水面、自然布点与玩家结构一致，仅贴图采样分辨率不同；UV 映射不变，预览贴图帧画面几乎无差别，仅极致放大时少一点细草与岩层纹理。全量贴图保持 3072² 不降分辨率。
   - **算法优化（无降质）**：`internal/mapgen/smoothnoise.go` 将 `renderAlbedo` 中 4 个平滑低频 fbm 场（nMacro 0.028 / nMeso 0.11 / shade 0.017 / 岩层 band 0.07）按 seed 用 goroutine 并行预计算到 1024²（每 field 4MB，最多缓存 2 个 seed 共 32MB），3072² 渲染时逐像素双线性上采样；这些场本身是平滑值噪声，最高 octave 在 1024² 下仍有 7+ 采样/周期，3072 截图对比原实现的 PSNR ≈ 74dB。`valueNoise` 用 int32 直接地板取整替换 `math.Floor(float64)`；`generateHeights`/坡度循环/`renderWaterMap` 改为按行并行（结果确定、与串行逐字节一致）。实测地形类完整生成由 0.50–0.60s 降到约 0.33–0.35s（冷/热 seed 相近），预览约 0.09–0.12s，为 3072 全量贴图保留原质量。
   - **瓦片渲染与流式上传**：`renderAlbedo` 把 3072²（或预览 1024²）按 `AlbedoTileGrid=8` 切成 64 个 30m 世界瓦片，由 worker 动态领取；每画完一块调用 `GenerateFromBaseStream` 的 `onTile`（紧密 RGBA 瓦片，384²×4=576KB）→ app 的 `genTiles` 通道 → 主线程 `Renderer.SubmitAlbedoTile` 用 `gpu.Device.WriteTextureRegion` 写入一块预先创建的 sRGB 3072² GPU 纹理（带完整 mip 层）的 mip0 对应矩形。地图完成后 `CommitAlbedoStream`，下一次 `Draw/updateMap` 调用 `promoteStream`：从 `m.Albedo` 并行生成 mip 1..N（sRGB 线性空间盒式滤波，LUT 近似加速）并用 `WriteTextureMip` 上传，然后原子替换当前 albedo 绑定组。这样 CPU 生成与 GPU 上传重叠，`map updated` 的主线程上传耗时从约 140–190ms 降到约 17ms（软件光栅器测试日志），且不降低 3072² 分辨率或 mip 数量。
   - **精确脏瓦片复用**：`mapgen/tiles.go` 为每个 30m 瓦片计算 `uint64` 输入签名（瓦片覆盖的地形网格 `Heights/WaterSurface/Slope/Moisture/Rim/bankDistance`＋条件雪线参数＋相交玩家农田 `Poly`/土路站点/草簇阴影位置），同 seed、season、分辨率的两个地图若某瓦片签名相同，则直接从旧 `Map.Albedo` 按行拷贝该瓦片（跳过 base/玩家农田/草簇阴影重绘）；`AlbedoReusedTiles` 记录数量并写入日志。`TestIncrementalAlbedoReuseMatchesFresh` 验证增量结果与全新 `Generate` 摘要逐字节相同，以及完全相同的输入 64/64 瓦片复用并逐字节复现。注意：连续调水/山/谷参数时，这些输入场几乎在每个瓦片都发生全局变化，因此典型 `reused=0/64`；该机制主要面向后续局部编辑/参数局部影响，当前调参提速主要来自瓦片并行与流式上传。

2. **后台生成 + 只保留最新请求（`internal/app`）**
   - 新增单 worker 生成协程与 1 格队列：每次请求带递增 token；队列满时丢弃旧请求，旧结果在主线程 `pumpGeneration` 中按 token 丢弃。渲染/输入主线程不再执行 `mapgen.Generate`。
   - 滑杆 `OnChange` 只更新参数并标记 `previewDirty`；`stepLoop` 首次调度延迟 60ms，之后拖拽期间按 220ms 节流持续触发预览任务；`OnCommit`（松手）取消待发预览并入队全量任务。预览结果不会覆盖 `a.params`，滑块值始终跟手；过期全量结果在参数已变时直接丢弃。
   - 新请求立即递增 `genSeq`（`atomic.Uint64`），worker 在 `GenerateFromBase` / `GenerateCancelable` 的协作检查点（地形行、布点网格、albedo 各行、结构叠加层/水体图循环）发现 token 过期后迅速中止并返回 `(nil,false)`；旧全量任务被新拖拽抢占时不会继续吃满 CPU。
   - 主线程 `stepLoop` 每帧 `pumpGeneration` 应用已完成结果，更新 `mapData`、`mapRev`、`mapDuration` 与 HUD 信号；日志区分 `map preview ... (preview)` 与 `map regenerated ... (async)`。

2.1 **分层复用（`mapgen.GenerateFromBase`）**
   - `Params` 提供三个分层 key：`GeometryKey`（Seed/ValleySize/MountainHeight/WaterLevel/ValleyRelief，决定高度场、水面、岸距与山口）、`SurfaceKey`（GeometryKey+Season，决定 albedo/水体贴图）、`PropKey`（SurfaceKey+ForestDensity+草屋/农田/土路站点，决定清理后的树木/灌木/岩石/草簇/阴影布点）。
   - `GenerateFromBase(base, params, detail, cancelled)`：若 GeometryKey、Season、草屋/农田/土路站点均不变且仅 ForestDensity 变化，则浅拷贝 base 复用不可变的高度场/贴图/水体图，恢复 `base.propRNG` 快照只重跑 `placeProps`、`clearYardPropsAll`、`clearFarmPropsAll`、`clearRoadPropsAll` 与 `computeStats`；结果与全新 `Generate` 逐字节一致；requested detail 分辨率与 base 不同、站点集合变化或范围外的参数变化则回退完整 `generate`（仍尽量复用瓦片）。实测仅改森林密度时全分辨率预览 `generate≈79ms`，松手全量请求因参数已匹配直接命中缓存 `generate≈0s`（相对完整 0.5–0.7s 降低约 85%）。

3. **渲染层按 key 增量更新（`Renderer.updateMap`）**
   - `mapResources` 记录已上传的 `geometryKey`/`surfaceKey`/`propKey` 与贴图分辨率。当新地图 `geometryKey` 与当前一致时走增量：`surfaceKey` 或贴图分辨率变化才重传 albedo/水体贴图（`uploadSurfaceTextures`，新贴图成功后才关闭旧贴图）；`propKey` 变化才重建道具实例与阴影实例（`uploadInstances`，草屋/农田/土路站点变化都会触发它）；地形/水面网格与未变层直接复用；`geometryKey` 变化才整套重建。
   - 效果：预览→全量同参数只重传贴图（`map updated: textures=true instances=false`）；森林密度变化只重建实例/阴影（`map updated: textures=false instances=true upload≈17ms`）；参数已匹配的全量结果 `textures=false instances=false upload=0s`。

4. **同步操作保持原语义**
   - 种子输入/生成按钮/随机种子/季节切换仍走同步 `regenerate` / `switchSeason`，但会先 `cancelAsyncGeneration` 清空队列并作废旧 token，避免后台旧结果覆盖新地图；季节交叉淡入逻辑不变。

### 12.3 剩余瓶颈与验证

- **4× MSAA**：`app/view.go` 的 `gpu.ViewProps` 请求 `SampleCount: 4`；`Renderer.Setup` 按 `dev.Features().MSAA4x` 取 4 或回退 1，terrain/water/props/shadow/composite/post 全部 pipeline 与季节过渡/后期离屏 target 使用同一采样数。过渡目标 4× 时颜色附件同时给出 `ResolveTarget`，合成 bind group 改采样 resolve 纹理；无 MSAA 设备自动回退单采样，不改变逻辑和截图接口。
- **后期调色（`postWGSL`）**：常规帧与季节过渡合成先画入 `postRT`（与表面同格式/采样数、带深度），再由全屏三角形渲染到表面：轻微降饱和（`mix(lum, col, 0.95)`）、冷阴影/暖高光分离、围绕 0.46 的 `1.045×` 对比曲线与 8.5% 四角暗角。`Draw`/`drawTransition` 尺寸变化时重建目标，`postPipe` 不可用时回退直接绘制表面。
- 对 ValleySize/MountainHeight/WaterLevel/ValleyRelief 这类真正改变地形的滑杆，全量 3072² 地表贴图仍是主要计算量（优化后整次生成约 0.33–0.35s，其中已缓存的平滑场采样、全分辨率 stroke/nFine 噪声、逐像素颜色混合仍受 CPU 核数限制；已放在后台，不阻塞拖拽）。交互时先用 1024² 预览（约 0.09–0.12s）流式刷新，松手全量瓦片在后台生成并逐块写入待提交 GPU 纹理，完成后只补 mip 1..N 并原子提升（测试日志 `albedo stream promoted: 3072px`、`map updated ... upload=17ms`）。若要继续压缩 CPU 生成，下一步可把 albedo 部分着色迁到 GPU。
- `mapgen`：`TestPreviewDetailKeepsMapLayoutWithSmallerTextures` 验证预览尺寸、与全量同高度/水面/布点数且确定性；`TestGenerateCancelableAbortsQuickly` 验证取消与未取消一致性；`TestGenerateFromBaseReusesLayersExactly` 验证森林密度快速路径复用 albedo 切片且结果与全新生成逐字节一致、地形参数变化回退完整生成。
- `app`：`TestSliderDragUpdatesParamAndRegenerates` 改为等待后台全量结果并验证最终贴图回到 3072px；`TestSliderPreviewUpgradesToFullQuality` 验证预览 1024px → 松手全量 3072px 的升级流程；`mapgen` `TestIncrementalAlbedoReuseMatchesFresh` 验证增量瓦片/流式回调重建结果与最终/全新生成逐字节一致，并覆盖非整除分辨率回退；`render` `TestStreamedAlbedoPromotesToSamePixels` 使用软件 GPU 逐瓦片写入、提升后回读 mip0/mip1，验证与 CPU albedo 逐字节一致。临时流式/提交 albedo 纹理使用 `Retained:false`，避免 NSGo retained shadow 额外分配并拷贝整张 37MB 纹理。`-target macos` 渲染测试日志确认预览/全量均流式提升（`albedo stream promoted: 1024px/3072px`），初始 `map rendered upload≈96ms`，全量只补 mip `map updated upload≈17ms`，森林密度快速路径 `generate=34–79ms` / `upload=11–34ms`，均无 GPU 状态错误；全集 46 项测试通过。

## 13. 沙盒建筑、农田与土路铺设

### 13.1 功能与交互（参考 `lk-build-1/2.mp4`）

- 底部工具栏在「塑造山谷」之后提供「建筑」「农田」「修路」按钮（`place-building` / `place-farm` / `place-road`）。点击进入铺设模式，按钮以金色描边与底色高亮；再次点击、按 Esc 或打开其它面板退出；放置后工具保持激活，方便连续铺设。
- **2×2 格笔刷**：光标吸附到最近的 1.5 m 网格交点。单击涂四格；拖动按 Bresenham 补齐中途的笔刷中心，斜向相邻的笔刷也有一格重叠。`fillEnclosed` 从包围盒外侧四邻域遍历，将闭合多边形的内部纳入选区和障碍检查，保留开放凹口。超出 80 格（建筑）或 120 格（农田）整笔拒绝，不截断。`placement_overlay.go` 投影 `StructurePolygonForCells` 的曲边范围，亮边显示当前笔刷，不可放置的格子标红。农田/土路障碍索引在地图版本变化时刷新。
- **1×1 土路笔刷**：`StructureRoad` 使用 1.5 m 单格笔刷，光标落在哪个格就高亮哪个格；拖动用 `rasterRoadLine` 把 Bresenham 的斜向双步拆成四邻接阶梯，保证每一格相连。道路不做 `fillEnclosed`，闭合圈只留环线不填内部；单次最多 600 格。预览用暖砂色，不可放置格标红。
- **统一提交**：`finishPaint` 取出涂选格子后调用 `NewStructureSite(kind, cells)` 归一化为 `StructureSite`，再走唯一的 `placeStructureSite(site)` → `Map.PlaceStructure(site)` 增量提交路径；`kind` 为 `StructureCottage` 时按不规则选区生成草屋（不能建在水里、越界、不连通或压到已有建筑或土路，树木/灌木/岩石/农田可覆盖，成院后清树/灌木/岩石/花卉并把非花卉杂草减半），`StructureFarm` 时生成围栏麦田（不能在水里、陡坡、已有建筑、已有农田或土路上；直接清除范围内的树/灌木/岩石/杂草与花卉，再填入麦田与麦穗），`StructureRoad` 时生成土路（不能在水里或已有建筑/农田上；可覆盖/重描已有土路，清除格内全部自然素材并绘制土路）。
- 鼠标拾取由 `render.Camera.GroundPoint` 对屏幕射线与可见地表/水面做 0.55 m 步进求交并二分细化；底部上方提示条随工具显示说明或拒绝原因。

### 13.2 放置与增量规则（`internal/mapgen/sites.go`）

- **统一结构模型与边界选项**：`Sites{Structures []StructureSite}`、`StructureSite{Kind, Cells, Seed, Boundary}`、`Structure{Kind, Pos, Cells, Width, Depth, Seed, Boundary, Poly, Huts}`；`BoundaryOptions{Smooth, Organic, CornerCuts, Simplify}` + `StructureKind.DefaultBoundary()` 提供统一开关（草屋/农田默认 Smooth+Organic，显式传 `Smooth:false` 保留直角格子边界；`StructureRoad` 固定返回空白选项即原始 1×1 格并集），`StructureKey`/`hashStructureSites` 均混入边界选项。`StructurePolygonForCells(cells, opts)` 统一生成轮廓：默认用 `organicRim` 消除阶梯、按世界坐标弯曲长边，再做三轮 Chaikin 和 RDP（容差 0.015 m），续画时已绘远端不会跳动，`Smooth:false` 返回原始格子并集边；`StructureKind` 区分 `StructureCottage`、`StructureFarm` 与 `StructureRoad` 的校验规则和素材，共用 `StructureSite/Structure` 与同一个放置入口。`WithStructure` 克隆追加保持 `Params` 可比较与快照不可变。**所有结构都是叠加层**：`GeometryKey` 只含种子与地形滑杆，不包含 Sites；`GenerateFromBase` 额外比较草屋、农田和土路的 `hashStructureSites(...)`，站点集合不同则回退完整 `generate(p, ..., base)`（仍用 base 做瓦片复用）。
- **草屋院子（`StructureCottage`）**：`NewStructureSite(kind, cells)` 归一化排序去重并采用 `kind.DefaultBoundary()`；`resolveStructure` 为所有结构生成统一的 `Structure`（含 `Boundary` 与 `Poly`）。`CellBuildable`/`canPlaceCottage` 校验：2–80 格、4 连通、地图边界内、每格 `cellDry`（中心+四角内缩高于水位 0.10 m）、不与已有草屋格子重叠。`Map.PlaceStructure` append `Structures`、更新 `Stats.Buildings`，清理该院落内的自然素材，局部重绘受影响地表瓦片；不调用 `Generate`、不重跑地形/布点/农田。
- **农田（`StructureFarm`）**：复用同一 `StructureSite/Structure` 与 `StructurePolygonForCells`；`FarmPolygonForCells` 是默认平滑选项的便捷包装。同一 `Poly` 用于预览、albedo 裁剪、麦穗散布与围栏。`CellFarmable`/`canPlaceFarm` 校验 2–120 格、4 连通、地图内、每格干燥、不压草屋格、不与已有农田格重叠，且中心坡度 ≤ 1.25；自然树/灌木/岩石/地被不再阻止铺田，成田时清除并替换为作物。初始地图不预生成自然田地或道路，`Map` 不再含 `Fields`/`Paths` 切片与 `generateFields`/`buildPaths`/`FieldAt`/`PathDistance`（`Stats.Fields` 仅统计农田结构数量）；`Map.PlaceStructure` 清除农田 `Poly` 内的全部自然树/灌木/岩石/草穗/花卉并刷新自然物统计，追加 `Structures`、更新 `Stats.Fields`，再把麦浪条纹绘入受影响地表瓦片并返回脏瓦片列表。
- **土路（`StructureRoad`）**：1 格起、最多 600 格，4 连通、地图内、每格 `cellDry`，不能与草屋/农田格重叠，但允许重描或相交已有土路；自然树木/灌木/岩石/杂草不阻挡土路，成路时调用 `clearRoadProps`（生成时 `clearRoadPropsAll`）清除路径格内全部自然素材并同步自然物统计。`Stats.Roads` 单独计数，不改变 `Buildings/Fields`。道路没有模型批次，只把土路叠加绘制进受影响的地表 albedo 瓦片。
- **结构清理与增量重绘（`overlay_props.go` / `repaint.go`）**：`clearYardProps` 移除落在草屋 `Structure.Poly` 内的树、灌木、岩石与全部花卉（`Tuft.Kind == 1`），对非花卉杂草按 0.1.7 第一次确认的方案 C：先按位置哈希保留约一半，再分区剔除——门前/短径走廊和远离栅栏处不留草穗（`Kind 2`），短径上不留草丛（`Kind 0`），靠栅栏保留零星草，总量不超过旧约一半；`clearFarmProps` 与 `clearRoadProps` 通过 `removeAllPropsIn` 清除农田/土路 `Poly` 内全部自然素材（不保留杂草）。院外数组顺序、坐标与颜色保持不变，随后刷新自然物统计。生成时在 `placeProps` 之后依次调用 `clearYardPropsAll`、`clearFarmPropsAll`、`clearRoadPropsAll`，被清草簇不会再把接触阴影烘焙进地表。院内地面由 `overlay_yard.go` 在同一个 `yardPlan` 上绘制：低对比院内地色、每栋屋墙基土圈、门前踩踏和主屋房门到共享 `build.YardGate` 内侧的淡磨损短径（穿墙/凹口/无合法院门时退回门前踩踏；边缘羽化且只在 `Poly` 内）。门位由 `internal/build/yardgate.go:YardGate` 以连续世界坐标算出（主屋正面轴线评分，候选段太短/跑出多边形时退回门前最近外边段，全无则闭栅栏），LOD0/LOD1 栅栏、`FencePostPositions`、接触影和柱影共用同一组端点。增量放置时 `PlaceStructure` 调用 `repaintStructureAlbedo`：按结构范围收集受影响瓦片（土路逐格加 3 m 安全边界，院落/农田取多边形包围盒外扩 3 m，覆盖短径羽化与邻接道路门槛接缝），再用 `repaintTilesFresh` / `paintFreshTile` 重算这些完整瓦片：`paintBaseTile`（同一 `groundStyle.pixel`，不改变调色板、草纹或细节蒙版）→ `paintYardTile` → `paintFarmTile` → 剩余草簇阴影 → `paintRoadTile`（含门口接缝）。因此增量只修复被清阴影并重新叠加现有院落/作物/土路，和全新 `Generate` 逐字节一致；`renderAlbedo` 对非复用瓦片也走同一套顺序。`computeAlbedoTileSigs` 同步混入院落几何/门位/短径、农田和土路站点，`PlaceStructure` 后刷新活地图瓦片签名供后续复用判断。
- 地形类参数（种子、山谷开阔度、山体高度、湖泊水位、地形起伏）变化仍清空 Sites；切换季节/森林密度保留手绘内容，其中季节切换的全量生成由 `applySites` 重建统一的 `Structures`（草屋 + 农田多边形并重画麦浪），森林密度快速路径复用自然地形/Albedo 并按 `p.Sites` 刷新 `Structures`。

### 13.3 渲染增量与网格

- **建筑资源与院落地表独立**：`mapResources.buildings` + `buildingShadows`，用 `Map.StructureKey(StructureCottage)` 跟踪；`updateMap` 在 `buildingKey` 变化时调用 `uploadBuildingResources` 重建草屋网格/实例/建筑阴影。近景院子由 `updateBuildingLOD` 按 95/72 px 阈值整院切到 `AppendYardDetailed` 的 LOD0 世界批次，远院保持原 LOD1 批次，详见 5.4。草屋、农田与土路站点同时进入 `PropKey`，所以放置三者都会触发 `uploadInstances` 重建清理后的自然物实例与阴影；`placeStructureSite` 把 `repaintStructureAlbedo` 返回的脏瓦片交由 `UpdateAlbedoTiles` 上传并重建 mip 链。地形、水体与地面底色均不重画。
- **农田资源与局部 albedo 更新**：`Map.StructureKey(StructureFarm)` 哈希季节 + 农田结构格子；`render.UpdateAlbedoTiles(m, dirty)` 用 `WriteTextureRegion` 只把受影响 albedo 瓦片写回当前 GPU 纹理的 mip0，再用 `writeMipChain(... includeBase=false)` 重建 mip 链，不重建地形/水体/自然物实例。`uploadFarmResources` 从农田 `Structures` 重建围栏网格（`FenceMesh` 沿 `Structure.Poly` 贴合地形生成木桩+横栏，0.1.8 默认单根略粗横梁）与一块独立的麦穗实例批次（`Map.FarmWheat(st)` 的位置/颜色/叶面受光材质；麦田使用 `custom.y=0.25` 进入稀疏慢摆分支），放入 `res.custom`；`updateMap` 在 `farmKey` 变化时只调用它。实测日志：`site placed: farm cells=11 ... incremental (no regenerate, tiles=1)` → `map updated: ... textures=false instances=false buildings=false farms=true albedo=3072 upload=0s`。农田与土路放置同样经 `UpdateAlbedoTiles` 上传重绘瓦片，并由 `PropKey` 变化触发自然物实例重建；土路不新增 GPU 网格/实例批次，只更新地表 albedo 与自然物批次。
- **围栏院子与小屋**：`mapgen.layoutYard` 按地势与门前净空选择 1–3 间房的落点和朝向。用分离轴检测完整屋顶与凹边的相交，屋顶面积预算为院子的 46%，屋顶外接圆之间留 1.4 m。`assets.AppendYard` 将整座院落合成一批世界空间网格。围栏沿 `Structure.Poly` 贴地，转弯处增加横杆中间采样，朝主屋门口的一跨换成带斜撑的木栅门。每间独立采样高度并投影，深冬沿用 `stone` 材质挂雪。
  - `structures.go` 和 `cottage_details.go`：错缝石基承托角柱、竖板墙和带横梁的山墙。正门留出凹入的门洞、渐变暗室与地板，台阶两侧摆长凳和花槽；一端山墙开木门，另一端伸出带斜撑、三层叠草和木桶的侧棚。竖板墙用四段顶点色做出接地微暗、中段受光与檐下冷阴影，石基按高度和冷暖石色变化，门窗有厚木框、2×2 格栅及暖冷渐变玻璃，门前木阶与室内地板均独立着色。主体偏移，为侧棚让位，所有部件随房宽等比缩放，仍收在原布局校验的 4 × 2.36 局部包围框内。
  - `thatch.go`：双坡各铺三层错落的草束，每束由深琥珀色根部过渡到受光草尖，檐口用长短不一的草尖和角部下垂构成参差轮廓；表面散布两片折面的金褐色草簇。微弯脊木带年轮切面，两组斜向交叉的浅色绳圈贴住原木并把短绳尾压进草里，脊上草带按低频起伏变化宽高。合批前将材质标签与局部横向坐标写入顶点 alpha（主顶用 X，侧棚用 Z），旋转后纤维仍顺坡。`propsWGSL` 按材质分别绘制：茅草/绳/脊草/木纹/石基各自使用方向性噪声与冷暖染色，并用 `fwidth` 淡出远处高频细节，不叠加任何外部贴图。
- **农田渲染**：`renderAlbedo` 按农田结构平滑 `Poly` 逐像素绘制地表；增量通过 `repaintStructureAlbedo` 使用同一 `paintFarmTile` 配色与条纹/垄沟/边缘羽化公式。六季阶段：春为暖湿棕土+明显垄沟+成行嫩苗（不再像深绿草坪），夏更密仍露土与行隙，初秋麦金，深秋留茬，初冬覆霜，深冬积雪保留垄沟起伏；`farmRowBasis(st.Seed)` 由农田种子派生统一行向，地面垄沟与 `FarmWheat` 麦簇网格共用该行向避免横竖相交；`Structure.Cells` 同时用于 `StructureKey` 与渲染围栏；`FenceMesh` 沿整圈多边形边界按总弧长均匀重采样（0.1.8 默认浅木单横梁、目标间距约 1.56 m；旧样式为 1.24 m 双横栏，院门另按 `build.YardGate` 统一开口），贴合地形闭合围栏。
- **门口朝路（`yard_roads.go`）**：新建房屋在 `resolveStructure` 中完成 `layoutYard` 后调用一次 `orientCottageToRoads`：只参考当时已经存在的土路结构，对每间小屋取其中心 15 m 内最近的土路格中心方向，在原院落 `Poly` 内检查 8 个候选用 `frontSpace` 仍合法的朝向，选择门向 `(-Right.Z, Right.X)` 与道路方向点积更大且至少超过 0.25 的朝向（要求比原朝向至少改善 0.12；已基本朝路则不动）。只旋转新小屋的 `Cottage.Right` 并保持中心/尺寸/院落不变；无路、路太远或没有合法朝向时保持 `layoutYard` 原设计。**已经建成的房屋是稳定状态**：之后修路只清除路径素材并绘制土路，不回调、不旋转既有院落/门/栅栏门，`StructureKey(StructureCottage)` 也不因后修路改变；`Params.Sites` 按建造先后解析，因此先修路后建房会朝路、先建房后修路保持原门向，重新生成也按相同站点序列复现。后续如需“附近必须有路才能建”应由放置校验/游戏规则约束，而不是渲染或布局重算。测试见 `TestCottageDoorTurnsTowardNearbyRoad` 与 `TestBuiltCottageKeepsDoorWhenRoadComesLater`。
- **土路渲染（`overlay_road.go`）**：`roadCellSet` 合并所有土路结构格（重叠/重描只绘制一次）；`paintRoadTile` 只在道路格影响范围内逐像素计算到 1×1 格中心的圆角连接带（半径 0.66 m）的有符号距离，再叠加低频宽度起伏、草缘咬口（`finger`/`hair`）、向外飞散的土点毛刺（`bristle`/`spike`/`fray`/`smear`）和沿路磨损断口（`wear`/`solid`）。内核使用暖砂土色、边缘压暗、碎石/斑点噪声，并把 terrain 细节蒙版按覆盖度压低；土路只写 albedo，不产生独立几何体。`activeGateSeams` 只把紧贴已有道路格的院门选为接缝，在已有道路格内部叠加与门口对齐的淡磨损门槛（不新增道路格、不在空地补路、不出现第二条并行小径）；`paintRoadTile` 同一步绘制土路与接缝。tile 签名与 `PropKey` 均混入土路站点及院落门位，增量/全新渲染一致。

### 13.4 验证

- `mapgen`：`TestStructureGridAndFarmPolygon` 验证统一 StructureSite 归一化/去重/排序、数量上下限、草屋/农田不同 kind 与种子、平滑边界保持在原始格子范围内且确定性、包含中心、外围未涂格仍在外部并确实存在非直角斜边；验证 `Smooth:false` 轮廓严格只有轴对齐边、`NewStructureSiteWithBoundary` 保留开关与 `DefaultBoundary` 默认值；`TestGenerateWithStructures` 验证草屋/农田均不改变 GeometryKey 与地形/水体、院内树/灌木/岩石/花卉清空且非花卉杂草约保留一半、院外顺序和值不变、统一 Structure 解析、初始地图 `Stats.Fields == 0`、麦浪改变 albedo、`FarmWheat` 在农田内生成、季节/预览一致；`TestYardClearsNaturalPropsInsideOnly` 单独注入树、灌木、岩石、花卉、草丛与草秆验证院内规则；`TestPlaceCottageIncremental` 验证增量院落与全新 `Generate` 逐字节一致、清理统计正确、`StructureKey(StructureCottage)` 随边界选项区分且农田 key 不变、拒绝重叠/不连通/水域格子；`TestPlaceFarmIncremental` 验证增量农田清除范围内全部自然素材、增量与全新 `Generate` 逐字节一致、自然树格也可铺田、`StructureKey(StructureFarm)` 变化而草屋 key 不变、拒绝重叠/水/草屋；`TestRoadPlacementAndPaint` 验证 1×1 土路清除格内素材、albedo 毛刺断续（不是实心色块）、增量与全新一致、重描/相交已有土路与水域限制；`TestGenerateFromBaseReusesLayersExactly` 覆盖草屋/农田/土路站点缓存回退。
- `TestCourtyardLayout` 验证小院、狭长地块、凹院和大院的房屋数、边界和间距；`TestOrganicLongEdges` 检查远离拐角的长边仍会弯曲；`TestProceduralMeshesAreValidAndDeterministic` 验证茅草屋与围栏网格；`TestCottageEnvelope` 检查旋转缩放后整屋不越界、法线和材质标签（茅草、木、石、玻璃、绳、脊草）齐全有效。
- `app`：`TestRoadBrush` 验证 1×1 单击、直线/斜向 4 连通阶梯、闭合圈不填充与重描允许；`TestPlaceRoad` 用真实鼠标输入拖动 5 格土路，验证 1×1 笔刷、清除自然素材、统计/albedo、增量刷新与 Esc 退出；`TestBrushPolygon` 覆盖建筑/农田单击、斜拖、边界、上限、圈内障碍与自然素材不阻挡；`TestPlaceBuildingAndFarm` 用真实鼠标输入分别涂选 14 格 L 形建筑和 19 格缺角农田：验证 2×2 笔刷、选区增长、曲边叠加层 `place-overlay`、松开后 map 指针不变、`mapRev` 仅 +1、`genSeq` 不变且无延迟后台生成；建筑院内树/灌木/岩石/花卉清零、杂草约保留一半且统计正确、院外保持不变；农田范围内自然物全部清除并换成麦田，院外不变，农田麦浪改变 albedo、已放置农田/建筑格子变红被拒绝；Esc 退出、地形滑杆清空站点。`keyStep` 按住 32 ms 修复 60 Hz 下偶发漏键；`TestWindowedHUD` 保持工具栏宽度回归。
- 截图验证：`VALLEYHAVEN_DEMO_SITES=1` 通过真实鼠标输入先增量放置缺口农田再增量放置带凹口的院子；`VALLEYHAVEN_DEMO_CAM=building|farm` 取近景；`VALLEYHAVEN_DEMO_HOVER=1|farm` 截取建筑/农田圆角涂选覆盖层；测试辅助环境变量 `VALLEYHAVEN_CAM="targetX,targetZ,dist,yaw,pitch"` 与 `VALLEYHAVEN_PANEL=terrain` 用于复现近景/全景与塑造山谷面板截图。截图策略：`scripts/shots.sh` 默认将全部 20 种画面（初秋默认、全景、深秋、正午/日落/夜晚、初冬/深冬/冰湖、林缘/湖岸/山泉/山口/山脊/塑造山谷面板及建筑/农田预览与组合）渲染到 `.gitignore` 忽略的 `.shots/`；`docs/screenshots/` 仅保留 6 张精选主图（默认、全景、深秋、草屋、围栏麦田、手绘组合），只在意向性视觉/UI 更新时手动更新，避免重复提交二进制大文件。当前初始地图均不含自动生成的田地与道路。

## 14. 相关文件索引

| 文件 | 作用 |
|---|---|
| `internal/assets/foliage.go` | `spray` 伞盖生成、放大后的阔叶树 / 针叶树 / 灌木变体 |
| `internal/assets/meadow.go` | 草簇、花丛网格（与低频漂移场配合成片） |
| `internal/assets/meshgen.go` | 顶点布局与线性色、树干/枝杈、岩石、草穗 |
| `internal/assets/structures.go` | 按涂选区域生成围栏院子与散布小屋（贴合平滑边界、高度/布局/阴影），以及贴合地形的木桩围栏网格 |
| `internal/mapgen/sites.go` | 统一 StructureSite/Structure 模型、草屋/农田/土路三种 kind 的校验、BoundaryOptions、StructurePolygonForCells、增量 PlaceStructure、FarmWheat |
| `internal/mapgen/roads.go` | 土路格集合、有符号连接带、毛刺/断口掩码与土路 albedo 绘制 `paintRoadTile` |
| `internal/mapgen/repaint.go` | 清理后的增量瓦片收集与 `paintBaseTile` / `paintFarmTile` / 草簇阴影 / 土路的统一瓦片重绘 |
| `internal/mapgen/yard_clean.go` | 院落/农田/土路范围内自然素材清理、院落杂草减半与统计刷新 |
| `internal/mapgen/yard_roads.go` | 新建小屋的附近土路检测与合法朝向下的门口朝路旋转（`orientCottageToRoads`） |
| `internal/mapgen/ground.go` | 共享地面调色板与 `groundStyle.pixel`（完整生成与增量重绘同一配方） |
| `internal/mapgen/ecology.go` | 季节林色、地被成片布点、岸边石草 |
| `internal/mapgen/shore.go` | 水线距离场 `bankDistance` |
| `internal/mapgen/color.go` | 草簇接触阴影与并行水体图（树/灌木/岩石投影由 GPU 动态绘制） |
| `internal/mapgen/albedo.go` | 8×8 瓦片化地表渲染、瓦片复用拷贝与流式 `onTile` 回调 |
| `internal/mapgen/tiles.go` | 瓦片输入签名（地形网格/雪线/玩家农田多边形/土路站点/草簇阴影） |
| `internal/mapgen/smoothnoise.go` | seed 级平滑低频噪声场缓存与双线性采样 |
| `internal/mapgen/generate.go` | 地形、湖溪、树木与岩石布点、`GenerateFromBase` 分层复用 |
| `internal/render/lighting.go` | 日夜时刻与季节光照计算、太阳/月亮弧线、时钟格式化与解析 |
| `internal/render/albedo_stream.go` | GPU albedo 纹理、mip 链生成、瓦片流写入与提升 |
| `internal/render/shaders.go` | 地形、水体、自然物（含岩石材质）、动态阴影（`shadowWGSL`）、季节合成与后期调色（`postWGSL`） |
| `internal/render/terrain.go` | 地形网格与仅湿单元水面网格 |
| `internal/render/camera.go` | 轨道相机、地表射线拾取（`GroundPoint`）与屏幕投影 |
| `internal/render/renderer.go` | 网格/阴影/草屋/农田围栏与麦穗独立资源上传、`buildingKey`/`farmKey` 增量刷新、场景 uniform |
| `internal/app/hud.go` | 顶栏、季节按钮、时间开关与底部工具栏（建筑/农田/修路按钮） |
| `internal/app/placement.go` | 铺设模式状态、2×2/1×1 笔刷、4 连通土路线、范围预览叠加层、提示与提交放置 |
| `docs/PLAN.md` | 目标画面、阶段计划与进度记录 |
| `internal/mapgen/params.go` | 季节常量、预览/全量贴图尺寸、分层 key（Geometry/Surface/Prop）与参数归一化（春季 = 4，初冬 = 5，深冬 = 6） |

## 15. 0.1.9 经营镜头、调色与季节光照

### 15.1 经营镜头（`internal/render/camera.go`、`internal/app`）

- 旧默认 `NewCamera/Reset` 保持 84m / 目标 `(-30,24)` / 偏航 -0.62 / 俯仰 0.92 / FOV 0.56，供沙盒、标题背景、无相机老存档使用。正式新局与正式局 F/HUD 重置使用经营镜头：`GameCameraDistance=60`、`GameCameraTarget(m)`、`Camera.ResetGame(m)`；有相机存档优先还原，`returnToTitle` 恢复标题旧构图。
- `GameCameraTarget` 只扫描自然地形网格：干地（高于局部水位 1.1m）、坡度 ≤0.58、林密度/环域、自然树 12m/22m 邻域、离中心距离；对基础分最优 +1.0 内的候选以 60m 固定投影计算画面可见水面占比 `visibleWaterFraction`（该长度也由测试/指标调用），0–12% 内最多奖励 1.0，>55% 惩罚，避免满屏湖面。无种子硬编码坐标、不读取玩家结构。
- `Map.NaturalTrees` 在 `placeProps` 后、结构清理前保存自然树只读快照；玩家院落/农田/道路清理不会改变 `GameCameraTarget`，`ResetGame` 前后目标一致。seed427 已建村庄目标 `(-5.40,29.60)`（主屋约 8.03%、3 屋+农田+30 路格同框）；seed512/513 五预设目标与可见水面见 `compare/camera.md`（lake 分别 `(-30.40,-25.40)` wf 0.124、`(-5.40,14.60)` wf 0.164）。
- 限制保留：距离 28–330、俯仰 0.42–1.32、目标边界、`GroundPoint`/缩放/平移/轨道操作不变。落子、切季、时间、窗口大小与设备重建不移动镜头。测试：`camera_test.go`（含 `TestGameCameraTargetSeesWaterWithoutFlooding`、真实小屋站点清理前后目标不变的 `TestGameCameraTargetIgnoresStructureSites`）、`internal/app/camera_019_test.go`（`TestOperatingCameraModesResetAndSave`、`TestFormalGamePracticeFlow` 固定 seed427 + 真实平移/缩放下 10/10）。

### 15.2 单层后期调色与季节光照

- 生产仍只有一次全屏 `postWGSL`（系数不变：去饱和 0.95、冷影/暖高光、对比度 1.045/枢轴 0.46、暗角 0.085）；`Renderer.SetPostGradeEnabled(bool)` 仅测试/截图夹具可关，正式零值默认开启。`drawTransition` 仍先将旧/新原始场景合成到 `postRT` 再调用一次 `drawPostPass`。
- 同帧开关统计（`compare/grade.md`、`logs/grade-compare.log`）：顶栏+dock 与设置纸质面板 `settings-card` 像素差均为 0（0/349680、0/3453472）；切季中段 `fade=0.517` 同帧 HUD 0 差；建造菜单现有约 0.96 alpha 半透明面板世界 4% 透出差 176869/705400、max 8/255（现有 UI 未改，非调色作用于 UI 层）。
- `internal/environment/lighting.go`：春/初冬/深冬保持原值，新增夏（更浓不黑）、初秋（暖金）、深秋（低柔冷光）三套 `seasonLighting`；不改地形/水系/自然物数量位置/随机数顺序、季节素材色板、农田阶段、时间流速与存档格式。`lighting_test.go::TestLightingSeasonsAreDistinct` 验证六季正午光色/天空/夜光区分与晨昏暖光。

### 15.3 资源释放诊断

- `internal/render/resource_stats.go` 提供 `Renderer.ResourceStats()` 计数器；`closePostTarget`/`closeTransitionTargets` 记录实际关闭日志，`Draw` 在表面尺寸变化时立即关闭过期 transition targets。resize 组日志 `RESOURCE019` 实测 `post_created=5/post_closed=4/transition_created=2/transition_closed=1/previous_closed=8`，seasons 组 `previous_closed=12`；真实 GPU 设备丢失无法在 nsgotest 触发，作为平台限制记录。

### 15.4 性能、证据与遗留

- 三版本累计性能（0.1.4 `fe98552` / 0.1.8 `e6f8a50` / 0.1.9 候选，同机同会话、同临时夹具各 3 轮，原始日志全保留）：相对 0.1.8 四场景帧间隔 P50/P95 与 CPU Generate/读档/落子全部在单版预算内（forest P95 -10.85%、village +6.28%、game-empty +4.77%、game-village +5.16%；CPU 同批次 Generate 142.0 vs 157.1ms）；**相对 0.1.4 累计 forest 旧路线 P95 `10.545→13.038ms`（+23.64%）超过 +15% 预算，0.1.9 通过且已由独立评审书面豁免**；根因是 0.1.8 同路线已较 0.1.4 +38.7%（0.1.5–0.1.8 已通过负载），0.1.9 无新增批次/通道/LOD 实例变化。**后续需做不改已通过视觉的降级或重新确认预算**，在 0.2.0 开工前或 `0.1.9-2` 做性能专项并补回归数据，不得写成“全部在预算内”。
- 新经营镜头路线可绘制量（0.1.9，`logs/perf/lod-*.log`）：game-empty 自然 35,748 实例/37 批/7,897,808 三角；game-village 自然 35,474/37/7,808,644 + custom 5 批/120,600 三角（建筑 LOD0 3 院/LOD1 2 院），与 0.1.8 一致。
- 证据包 `.shots/art/0.1.9/{r01,r02}`（git 忽略；r02 归档 `r02.tar.gz` 含 before/after/after-probe/grade/motion/compare/logs/manifest/patch）：`compare/final.png` 为 0.1.3 base → 0.1.8 旧机位 → 0.1.9 实际经营镜头（`final-legacy.png` 保留旧五机位防回退），`compare/camera*.png`、`compare/grade.png`、`compare/seasons.png`、`compare/farm-seasons.png`、`compare/times.png`、`compare/water-highland.png`；确定性摘要五组相等、60 帧两遍对齐 0 告警（max mean_abs 0.0002）；运动 day/seasons/resize/practice 41 帧与真实拒收日志；全部复现命令见 `r02/manifest.md` 与 `docs/plans/0.1.9.md`。
- 相关文件索引补充：`internal/render/camera.go`（经营镜头目标/水面可见评分）、`internal/mapgen/generate.go`（`NaturalTrees` 只读快照）、`internal/environment/lighting.go`（六季光照基调）、`internal/render/resource_stats.go`（资源生命周期计数）、`internal/app/art_019*`/`camera_019_test.go`（0.1.9 截图/调色/实操夹具）、`scripts/artevidence/recipes/0.1.9.json` 与 `patches/0.1.9-baseline-fixture.patch`（0.1.9 配方/基线补丁；`align.go` 支持 `art019 shot:` 状态解析）。
