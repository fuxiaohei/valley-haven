# 渲染性能优化记录（Phase 0–1）

基线提交：`1497992`（优化前）。所有阶段在保持现有画质的前提下推进：分辨率、4x MSAA、阴影贴图 768²/2048²、LOD 阈值、素材精度、植被密度、地图生成结果、光照/季节/天气效果与玩法规则不变。

## Phase 0 — 性能基准与统计（`00397be`）

新增 `TestPerfSuite`（`internal/app/perf_suite_test.go`）和渲染统计（`internal/render/perf_stats.go`）：

- 场景：`forest_far`、`forest_near`、`village_dense`、`orbit`（连续缩放/旋转/平移）、`building_zoom`（连续推拉跨越院落 95/72px LOD 阈值，Phase 2 补充）、`build`（连续增量建造/铺路）、`time_flow`、`season_switch`、`paused_static`。
- 每个场景预热 2s、采样 3s；记录帧间隔 P50/P95/P99/max/mean、Draw Call、提交三角形、实例数、CPU 每帧分配字节/次数/GC、渲染资源重建次数（map upload/update、实例缓冲创建、自然物/建筑 LOD、接触影、阴影 mask）及各重建 CPU 耗时。
- 运行单个场景（独立进程）：
  `VALLEYHAVEN_PERF_SUITE=orbit VALLEYHAVEN_PERF_ROUND=1 go tool nsgo test -target macos -run TestPerfSuite ./internal/app`
- `VALLEYHAVEN_PERF_SUITE=all` 顺序运行全部 9 个场景。
- 原有 `TestPerfRoute`（forest/village 固定推拉路线）与 `perf_frame.go` 接口保持兼容。

初始基线日志：`.shots/perf-opt/phase0-baseline.log`（git 忽略）。

## Phase 1 — 低风险基础优化

1. **阴影 patch 单四边形**：`shadowPatchX/Z` 14×6 → 1×1。mask 顶点着色器对 corner 为仿射映射，1×1 四边形与细分网格插值结果等价，mask 提交三角形减少约 84 倍（整体提交三角形减少约 54 万/帧）。
2. **LOD 临时切片复用**：`selectNaturalLODInto` / `selectBuildingLODInto` 复用渲染器内的 scratch 切片；原列表临时 map 与每帧切片分配移除。
3. **相机/地图未变跳过 LOD 判断**：以相机位置 + 视口高度 + 地图 revision 为 key，静止帧不再遍历全部自然物/建筑做投影判断。
4. **阴影视野范围缓存**：`shadowMaskBoundsFor` 改为固定数组求交并去掉堆分配；`Renderer.shadowMaskMappingFor` 以相机 frustum/投影/视口为 key 缓存结果。
5. **热路径日志与临时对象**：移除 `updateNaturalLOD` / `updateBuildingLOD` 的每次重建日志；`renderShadowMask` 去掉闭包与变长参数切片分配；`app.stepLoop` 复用按键 map/slice。

### Phase 0 → Phase 1 同机单轮对比（`round=p0-baseline` vs `p1-phase1`）

帧时间受 120Hz 呈现节奏与后台负载影响，单轮 P50/P95 只作参考；确定性指标（提交三角形、CPU 分配、GC、重建计数）是 Phase 1 的主要收益。

| 场景 | P50 (ms) | P95 (ms) | 提交三角形/帧 | 分配 B/帧 | GC | natural lod 重建 ms |
| --- | --- | --- | --- | --- | --- | --- |
| forest_far | 8.34→8.29 | 9.27→10.76 | 8.90M→8.36M | 160k→122k | 0→0 | 0→0 |
| forest_near | 8.30→8.47 | 10.18→10.44 | 11.13M→10.59M | 159k→122k | 0→0 | 0→0 |
| village_dense | 8.34→8.23 | 9.17→10.43 | 10.08M→9.51M | 161k→123k | 0→0 | 0→0 |
| orbit | 9.29→8.95 | 10.53→10.86 | 12.75M→12.18M | 12.36M→5.05M | 13→5 | 1394→1302 |
| build | 8.87→8.65 | 47.06→47.08 | 11.69M→11.11M | 11.60M→10.46M | 6→6 | 140→128 |
| time_flow | 8.39→8.31 | 9.88→11.36 | 11.68M→11.11M | 170k→135k | 0→0 | 0→0 |
| season_switch | 9.10→8.95 | 16.89→16.79 | 13.36M→12.79M | 2.21M→2.12M | 2→2 | 0→0 |
| paused_static | 8.40→7.98 | 9.33→11.57 | 11.68M→11.11M | 160k→123k | 0→0 | 0→0 |

Phase 1 定向证据：

- `go tool nsgo test ./internal/render`：30 passed；新增 `TestNaturalLODSliceReuseMatchesFresh` 验证复用切片与全新分配结果逐位一致。
- `TestSdanCompareRenders`（`sdan-village`，固定 elapsed 消除风摆时序差）同机位 before/after：平均绝对差 0.000394/255，仅 14 个像素差 >2（阴影 mask 插值舍入），确认阴影 patch 简化无可见回归。
- 后续阶段目标（Phase 2 建筑 LOD、Phase 3 实例缓冲持久化、Phase 4 阴影缓存与地形合并、Phase 5–6 分块/增量、Phase 7 Shader）仍按原计划推进；Phase 0 数据中 `orbit` 的 `inst_buffers=6480 / natural_lod=180`、`build` 的 P95≈47ms 与 `map_updates=18`、静止场景每帧 `shadow_masks=362` 已给出明确优化靶点。


## Phase 2 — 建筑 LOD 重建优化

实现（`internal/render/building_cache.go`、`contact.go`、`resources.go`、`draw.go`、`lod.go`）：

1. **接触影拆分为自然物 / 建筑两半**：`contactNatural`（树/灌木/岩石）与 `contactStructure`（屋基 + 栅栏柱脚）各自网格与上传；渲染沿用同一 `contactPipe` 与 MAX alpha 合成。自然物半仅在 `PropKey` 变化时重建，建筑 LOD 切换只重建结构半。
2. **院落模型缓存**：每个 cottage 结构缓存 LOD0/LOD1 两档 `customProp`（`yardMeshCache`），LOD0 首次近景时懒构建；切换 LOD 只交换 `res.buildings` 中的指针，不重算/重传几何。结构指纹（`structureFingerprint`）保证新增/变更院落只重建受影响条目，放置新建筑时既有院落缓存保留；新增结构保留既有院落的 near/far 状态，避免放置帧二次切换。
3. **保留屋顶投影**：屋面投影只依赖小屋结构，`updateBuildingLOD` 不再重建 `buildingShadows`，仅在建筑集合变化时更新。
4. **栅栏柱投影按结构缓存**：`postShadowCache` 按结构指纹 + LOD 档位 + 栅栏样式缓存柱位；LOD 切换只重算发生切换的院落，其余复用；已存在的 `postShadows` 实例缓冲原地重写（`uploadShadowBatch`），不重新创建 GPU 缓冲。
5. 新增单元测试 `building_cache_test.go`：拆分接触影与合并构建逐顶点/索引一致；缓存栅栏柱投影与直接构建一致；结构指纹对屋向/院落多边形变化敏感。

### 同机对比（`building_zoom`，12 次建筑 LOD 切换）

| 指标 | Phase 1 父提交 (`552f576`) | Phase 2 | 变化 |
| --- | --- | --- | --- |
| building_lod 总耗时（12 次） | 167.65 ms | **4.76 ms** | 约 −97%（单次约 14.0 → 0.40 ms） |
| contact 重建总耗时 | 55.37 ms | **4.00 ms** | 约 −93% |
| CPU 分配 B/帧 | 11.37M | 5.01M | −56% |
| GC 次数（3s） | 16 | 7 | −56% |
| P50 / P95 / P99 (ms) | 13.12 / 19.70 / 23.79 | 12.52 / 17.40 / 19.84 | 改善 |
| Draw Call 中位 | 51 | 58 | +7（每院一次绘制） |

`build` 场景（18 次增量放置）：`building_lod_ms` 36.4→3.97ms（保留既有院落 LOD 状态后仅新增院落按需切换），`contact_ms` 90.0→80.1ms（剩余主要是自然物接触层，Phase 6 随增量更新处理）；`inst_buffers` 1054→1032。

视觉核对：`TestSdanCompareRenders`（`sdan-village` 固定 elapsed）Phase 1 vs Phase 2 同机位：232 个像素差（max 7/255，均值 0.000044/255），同版本重复渲染 0 差异；接触层拆分、缓存投影与院落缓存未见可见回归。

定向验证：`go tool nsgo test ./internal/render` 33 passed；`TestValleyRenders`、`nsgo check`、`game check`、`game project check` 通过。

## Phase 3 — 自然物 LOD 与实例缓冲优化

问题（Phase 2 后的 `orbit` 拖动场景）：相机每帧移动都会触发自然物 LOD 判定，约一半帧只翻少数几个草/树仍会全量重建：`natural_lod=180`、`inst_buffers=6480`（每次 36 个新 GPU 缓冲）、`natural_lod_ms=1283.68ms`、分配 4.9MB/帧、GC 10 次/3s，拖动时 fps 从 120 掉到 113。

实现（`internal/render/lod.go`、`resources.go`）：

1. **CPU 侧实例数据缓存**：`uploadInstances` 按地图顺序为每个自然物缓存 `transform/color` 与 far/near slot（`naturalPropInstance`），并维护每 slot 的成员数组与实例数组；草簇的 `shadeAt` 着色、树形缩放/旋转矩阵只计算一次。
2. **持久化实例缓冲**：自然物 slot 使用持久的 `InstanceBuffer`，只在首次需要或容量不足时创建；近景 slot 首次使用时按该 slot 的最大可能成员数（`maxSlotCount`）一次分配容量，之后拖动过程中不再创建/销毁 GPU 缓冲。CPU 侧成员/实例切片也按最大成员数预扩容，拖动期间无分配。
3. **局部迁移**：选择函数保持原 LOD 阈值与状态机不变；`updateNaturalLOD` 对比新旧状态，只对发生翻转的物体执行 O(1) swap-remove（旧 slot）+ append（新 slot），`transform/color/material` 直接取缓存；只重写被标记 dirty 的 slot 缓冲，其他 slot 不动。
4. 新增单元测试 `natural_lod_test.go`：验证 `moveProp` 的 swap-remove/append 记账、数组对齐、transform/colour 保持、dirty 标记与 no-op 行为。

### Phase 2 → Phase 3 同机对比（`orbit`，3 秒连续缩放/旋转/平移）

| 指标 | Phase 2 (`047be0b`) | Phase 3 | 变化 |
| --- | --- | --- | --- |
| natural_lod 重建总耗时 | 1291.76 ms | **176.38 ms** | −86% |
| GPU 实例缓冲创建次数 | 6480 | **0** | 消除重建抖动 |
| CPU 分配 B/帧 | 4.94M | 1.47M | −70% |
| GC 次数（3s） | 10 | 2 | −80% |
| P50 / P95 / P99 (ms) | 8.688 / 9.996 / 10.529 | **8.332 / 8.402 / 9.264** | 回到 120Hz 节奏 |
| 日志 fps（独立运行） | 119 → 113（跌破 115） | **120 / 120 / 120 / 119** | 拖动稳定 |

`build` 场景（18 次增量放置）中 `natural_lod_ms` 129.99→28.98ms、`inst_buffers` 1032→708；放置触发的 map 全量上传仍主要在 Phase 6 处理。剩余 drag 期间约 1ms/变化帧用于重写受影响的大 slot（草/花）缓冲，已不再导致掉帧；后续如需要可在 Phase 5 空间分块时进一步局部化上传。

视觉核对：`TestSdanCompareRenders`（`sdan-village` 固定 elapsed）Phase 2 vs Phase 3：137 个像素有差异，max 10/255，均值 0.000025/255（实例顺序变化带来的亚像素差异）；画面无可见回归。

定向验证：`go tool nsgo test ./internal/render` 34 passed；`TestValleyRenders`、`nsgo check`、`game check`、`game project check` 通过。

## Phase 4 — 地形合并阴影接收与阴影 Mask 缓存

实现（`internal/render/shaders.go`、`renderer.go`、`draw.go`、`resources.go`、`shadow.go`、`shadowlayers.go`）：

1. **方向阴影接收折进地形 pass**：`terrainWGSL` 直接采样 768² 主 mask 与 2048² 栅栏柱 mask，并按原 out-of-mask 规则返回覆盖率写入场景 alpha（`scene.fade.w` 作为 dir 层开关，关闭时不采样）。删除原 `shadowReceivePipe` / `shadowReceiveWGSL` 第二遍 131,072 三角形地形绘制。
   - 设备 `MaxBindGroups=4`，因此把地形原来的 group2（albedo 采样）与阴影 mapping uniform / 两张 mask 纹理 / sampler 合并为专用 `terrainShadowLayout` bind group；每个地图资源按 2 个 crossfade slot 缓存 `terrainShadowBG`，albedo 纹理更换时重建。
   - 地形 pass 的 alpha 采用 **replace**（`One/Zero`）：地形是场景首个绘制且目标清为 alpha 0，随后水面写 0、接触层继续用原 `MAX` alpha 合成、apply pass 仍只统一着色一次。这样合成语义与旧的「地形 alpha 0 + 第二遍 receiver MAX 覆盖」逐像素一致（已用固定 elapsed 截图对拍验证）。
   - 顺带移除 `shadowMaskSampleBG` 与 `shadowMaskSampleLayout`，`DegradeReason` 改检查 `terrainPipe` / `terrainShadowLayout`。
2. **阴影 mask 缓存**：为两个 crossfade slot 各保存 `shadowMaskCacheKey`（世界 mapping、太阳方向/强度、阴影透明度、地图 rev、方向投影批次版本 `shadowCasterVersion`）。输入未变时跳过主 mask 与 post mask 两个 pass，直接复用 retained mask 纹理；`shadowCasterVersion` 在 `uploadInstances` / `uploadPostShadows` / `uploadBuildingShadows` 后递增，建筑 LOD 切换栅栏柱投影也会正确失效。静止相机/暂停时间下静止场景每帧 `shadow_masks` 从约 240–360 降到 **0**；`build` 场景放置之间与 `season_switch` 静止阶段同样复用。
3. **mapping uniform 去重**：`writeShadowMaskMapping` 在 `shadowMaskMapping` 未变时跳过 16B uniform 写入。
4. 新增单元测试 `TestShadowMaskCacheKeyTracksInputs` 覆盖 mapping / 光照 / caster 版本 / 地图 rev 变化时 key 必须变化。

### Phase 3 → Phase 4 同机对比（`all` 场景，同轮机器负载）

| 指标 | Phase 3 (`0297d3f`) | Phase 4 | 变化 |
| --- | --- | --- | --- |
| 静止场景阴影 mask 渲染次数/3s（forest_far / forest_near / village_dense / paused_static） | 250 / 268 / 248 / 237 | **0 / 0 / 0 / 0** | 仅首帧渲染一次 |
| `time_flow` shadow_masks | 233 | **180** | 时间流动中相同光照帧复用 |
| `building_zoom` shadow_masks | 243 | **152** | 静止镜头帧复用 |
| `build` shadow_masks（18 次放置） | 172 | **18** | 每次放置刷新一次 |
| `season_switch` shadow_masks | 218 | **3** | 过渡两 slot 首帧渲染后复用 |
| 静止场景 Draw Call 中位（village / paused） | 58 | **53** | 去掉 receiver 1 + 缓存 mask 4 |
| 静止场景提交三角形/帧（village / paused） | 9,505,361 / 11,111,627 | **9,367,421 / 10,973,687** | 每帧少 131,072（地形第二遍） |
| 静止场景提交实例/帧 | 38,973 | 35,539 | 缓存帧不再提交 mask caster 实例 |
| `orbit` 提交三角形中位 | 12,176,008 | **12,044,936** | −131,072；Draw Call 58→57 |
| `build` CPU 分配 B/帧 | 14.29M | **13.63M** | 略降 |

静止场景帧时间仍受 120Hz 呈现与同轮系统负载影响（该轮 P50 约 12ms 基线），但每帧 GPU 提交量、mask pass 与 Draw Call 的确定性下降已体现；`orbit` 拖动时相机 mapping 持续变化，mask 仍需重绘，收益主要来自地形第二遍消除。

视觉核对：
- `TestSdanCompareRenders`（`sdan-village` 固定 elapsed）Phase 3 vs Phase 4：186 个像素有差异，max 12/255，均值 0.000026/255；`VALLEYHAVEN_SHADOW_LAYERS=dir` 单层对比 64 像素差、max 7/255，接触/遮罩合成无可见回归。
- 调试期间用 `fract(world_x*0.1)` 探针验证：新地形 alpha 覆盖与原 `shadowReceive` 采样坐标一致；发现 terrain pass 的 alpha Max blend 与旧 receiver 合成不等价后改为 alpha replace，`VALLEYHAVEN_SHADOW_LAYERS=dir` 探针图逐像素一致，正式 dir 层仅 10 像素差 >2/255。

定向验证：`go tool nsgo test ./internal/render` 35 passed；`TestValleyRenders`、`nsgo check`、`game check`、`game project check` 通过。
