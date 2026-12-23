# 驾驶（driving）

> 驾驶与载具控制。

共 5 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 漂移蓄力后释放加速 · `driving-drift-boost`

> 弯道里多维持一会儿漂移，换取出弯时更长的加速。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/driving-drift-boost/
- 标签：timing, precision, risk

**规则**

入弯后维持侧滑，积累加速奖励，并用方向输入调整行驶路线。松开漂移键会把已积累的奖励转成短暂加速。玩家要判断还能安全蓄多久，以及出弯后有没有足够空间使用加速；漂移本身不等于越久越好。

**核心循环**

1. 观察弯道和出口
2. 入弯并维持漂移
3. 修正路线与观察蓄力
4. 松开漂移，利用加速

**设计取舍**

- 继续蓄力还是现在放开，避免冲到路外？
- 下一弯很近，值得把这次加速蓄满吗？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 蓄力分档 | 档位之间的距离决定玩家会不会冒险再撑一小段。 |
| 漂移可修正幅度 | 修正余地越小，入弯位置越重要；余地太大会削弱路线取舍。 |

**代表案例**

- **马力欧卡丁车8 豪华版**（Mario Kart 8 Deluxe）：漂移持续后轮胎出现不同颜色的火花；此时松开漂移键，按已到达的档位获得小型涡轮加速。
  - 观察要点：轮胎旁可见黄橙色漂移火花，提示已积累加速档位；释放后的持续时间需结合规则理解。
  - 来源：[Nintendo-hosted guide / GameWith](https://www.nintendo.com/jp/ichikara/aabpa/index_en.html)
  - 图片出处：[游戏商店/官方页面](https://www.nintendo.com/jp/ichikara/aabpa/index_en.html)（原图：`https://images.loopyhop.com/gameplayatlas/183c43ce3cf7fb922f980597.avif`）
- **索尼克与全明星赛车：变形**（Sonic & All-Stars Racing Transformed Collection）：持续漂移可储存加速，松开漂移键后释放；漂移期间仍能有限修正方向。
  - 观察要点：系统参考图：车辆在起伏赛道上行驶；画面没有呈现漂移蓄力档位、倒计时输入或特技奖励结算。
  - 来源：[SEGA manual / third-party archive](https://manuzoid.com/manuals/AMBym-Sega%20Sonic%20%26%20All-Stars%20Racing%20Transformed%2010086620023%20User%20manual)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/212480/Sonic__AllStars_Racing_Transformed_Collection/)（原图：`https://images.loopyhop.com/gameplayatlas/f2cc3243b81e11cda4e39b9a.jpg`）

**对比**

马力欧卡丁车用火花颜色明确分档；索尼克的手册强调持续漂移与有限方向修正。两者都把弯中路线与出弯速度连在一起。

**组合建议**

组合提案：配送任务有截止时间，但急弯后紧接卸货点，玩家要判断加速节省的时间是否值得增加停车难度。

**相关机制**：空中调整车身，准备落地（`driving-air-balance`，驾驶）；腾空做动作换取加速（`driving-air-stunt`，驾驶）；跟在前车后借势超越（`driving-slipstream`，驾驶）；倒计时中踩准起步蓄力（`driving-start-charge`，驾驶）

**上手演练**

- 情境：教学原型中，一个长弯后接直道；当前漂移已达到第一档。
- 行动：玩家多保持半秒，向弯内轻微修正。
- 结果：第二档亮起，松开后得到更长加速，但车已靠近路边。
- 下一步：玩家先回到安全路线，再决定下一弯要不要更早入弯。

**小原型**

- 范围：small；交互：solo
- 第一步：用俯视方块小车、一个弯和两档蓄力条，先验证松开时机。
- 常见坑：先做稳定可预测的转向；漂移反馈不清时，增加车型和赛道只会放大问题。
- 可观察的试玩问题：玩家能否说清楚为什么这一弯提前松开，下一弯继续蓄力？

---

## 跟在前车后借势超越 · `driving-slipstream`

> 先保持追随位置取得速度优势，再找机会侧移超车。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/driving-slipstream/
- 标签：spatial, timing, risk

**规则**

前车后方形成有利的跟随区域，后车进入并保持位置，便可降低阻力或触发短时加速。玩家随后选择继续跟随，还是趁速度差侧移超越。不同实现可能采用连续的空气阻力变化，也可能采用计时后发放的加速奖励。

**核心循环**

1. 找到前车的跟随区域
2. 保持距离与对齐
3. 观察速度差和前方空间
4. 侧移超车或继续跟随

**设计取舍**

- 继续跟随积累优势，还是在路变窄前立刻超车？
- 前车将要刹车，还值得紧跟吗？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 有效跟随范围 | 范围越窄越考验对齐；过宽会让跟随几乎无需操作。 |
| 收益形成方式 | 持续减阻鼓励长期选位；延时加速会制造等待完成再超车的节点。 |

**代表案例**

- **马力欧卡丁车8 豪华版**（Mario Kart 8 Deluxe）：贴近前方车辆并持续跟随，出现气流效果后可获得短暂速度提升，帮助从后方追近。
  - 观察要点：后车周围的白色气流与教程箭头标出跟车效果；继续跟随多久才得到奖励仍需看规则。
  - 来源：[Nintendo-hosted guide / GameWith](https://www.nintendo.com/jp/ichikara/aabpa/02_en.html)
  - 图片出处：[游戏商店/官方页面](https://www.nintendo.com/jp/ichikara/aabpa/02_en.html)（原图：`https://images.loopyhop.com/gameplayatlas/89d6fbeab32d13fa9cfa30d3.avif`）
- **跑车浪漫旅7**（Gran Turismo 7）：官方赛事指南解释：跟近前车可减小空气阻力，在直道形成速度差，再利用这个差距超越。
  - 观察要点：系统参考图：驾驶舱视角可见前方车群与弯道；单帧不能证明跟车减阻或速度差。
  - 来源：[Official Gran Turismo competition guide](https://www.gran-turismo.com/us/gt7/news/00_3148908.html)
  - 图片出处：[游戏商店/官方页面](https://www.playstation.com/en-us/games/gran-turismo-7/)（原图：`https://images.loopyhop.com/gameplayatlas/c806fd528e5079c9b79c3118.avif`）

**对比**

马力欧卡丁车把跟随变成可感知的短时加速；跑车浪漫旅以减阻形成的速度差解释超车机会。

**组合建议**

组合提案：双人配送车由一人驾驶、一人观察前方和侧后方，在跟随与超车之间协商；先用同屏验证分工。

**相关机制**：腾空做动作换取加速（`driving-air-stunt`，驾驶）；漂移蓄力后释放加速（`driving-drift-boost`，驾驶）；倒地救援与掩护（`cooperation-downed-revival`，合作）；分头就位，同步触发（`cooperation-synchronized-triggers`，合作）

**上手演练**

- 情境：教学原型中，前车正在直道行驶，后车略慢，弯道将近。
- 行动：玩家把车对准前车尾部，保持短距离跟随。
- 结果：后车取得速度优势，但继续直行即将追撞前车。
- 下一步：玩家选择侧移超越，或先减速放弃这次机会。

**小原型**

- 范围：small；交互：solo
- 第一步：用两条车道、一辆固定速度的前车和一个跟随区域，不必先做完整竞速对手。
- 常见坑：前车减速与碰撞距离必须清楚，否则跟随失败会显得随机。
- 可观察的试玩问题：玩家是否会为超车时机主动离开最佳跟随位置？

---

## 倒计时中踩准起步蓄力 · `driving-start-charge`

> 比赛开始前的一次或几次油门输入，决定起步能否抢得速度。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/driving-start-charge/
- 标签：timing, precision, dexterity

**规则**

倒计时提供可预测的声音或画面提示。玩家在有效窗口踩油门，积累或触发起步加速；过早、漏按或错误节奏可能失去奖励。回合从辨认提示开始，以看到起步结果并调整下一次时机结束，适合短距离反复练习。

**核心循环**

1. 识别倒计时提示
2. 在窗口内踩油门
3. 看起步加速或失败反馈
4. 下一次调整输入时机

**设计取舍**

- 采用稳妥的宽窗口，还是追求更精确的高收益时机？
- 连按蓄力时，继续追下一次提示还是保住当前掌握的节奏？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 有效输入窗口 | 宽窗口易上手；窄窗口需要更清楚的声音、动画和失败原因。 |
| 失败损失 | 只失去奖励适合学习；额外起步迟滞会让抢按风险更大。 |

**代表案例**

- **马力欧卡丁车8 豪华版**（Mario Kart 8 Deluxe）：倒计时到“2”时开始按住加速可触发火箭起步；更准确的时机延长加速，按得太早则会失败。
  - 观察要点：起跑线、绿色信号与车尾加速火焰呈现成功起步后的反馈；精确按键时机不在单帧中。
  - 来源：[Nintendo-hosted guide / GameWith](https://www.nintendo.com/jp/ichikara/aabpa/index_en.html)
  - 图片出处：[游戏商店/官方页面](https://www.nintendo.com/jp/ichikara/aabpa/index_en.html)（原图：`https://images.loopyhop.com/gameplayatlas/e98f959510a0cebf34050df1.avif`）
- **索尼克与全明星赛车：变形**（Sonic & All-Stars Racing Transformed Collection）：通常可随倒计时提示分次踩下并松开油门，为起步加速逐级蓄力；部分计时挑战的起步流程不同。
  - 观察要点：系统参考图：车辆在起伏赛道上行驶；画面没有呈现漂移蓄力档位、倒计时输入或特技奖励结算。
  - 来源：[Community guide / Steam](https://steamcommunity.com/sharedfiles/filedetails/?id=157677829)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/212480/Sonic__AllStars_Racing_Transformed_Collection/)（原图：`https://images.loopyhop.com/gameplayatlas/f2cc3243b81e11cda4e39b9a.jpg`）

**对比**

马力欧卡丁车重点是一处开始按住的时机；索尼克通常需要跟随连续提示多次输入。

**组合建议**

组合提案：餐车先把锅预热到合适区间，再用准确起步让热食尽快送出；两个时机窗口可以重叠，产生注意力分配。

**相关机制**：空中调整车身，准备落地（`driving-air-balance`，驾驶）；腾空做动作换取加速（`driving-air-stunt`，驾驶）；漂移蓄力后释放加速（`driving-drift-boost`，驾驶）；定量配料（`cooking-measurement-precision`，烹饪）

**上手演练**

- 情境：教学原型提示灯每秒变化一次，最后一次亮起后有短暂输入窗口。
- 行动：玩家看见最后提示后按住油门。
- 结果：车获得起步加速，反馈条显示本次输入略晚。
- 下一步：下一次尝试提前少许，比较起步距离。

**小原型**

- 范围：small；交互：solo
- 第一步：做倒计时、一个按钮和三秒直线冲刺，并在每次结束后显示早晚偏差。
- 常见坑：先处理输入延迟与提示同步，避免玩家被设备差异误导。
- 可观察的试玩问题：只看反馈，玩家是否能稳定地把下一次输入往正确方向调整？

---

## 腾空做动作换取加速 · `driving-air-stunt`

> 把跳台提供的短暂腾空时间，变成额外动作和速度奖励。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/driving-air-stunt/
- 标签：timing, risk, dexterity

**规则**

玩家经过跳台或落差时获得动作窗口，在起跳时或空中输入特技，成功后获得加速奖励。窗口的位置和可连续动作次数由规则决定；玩家既要找到可利用的地形，也要判断剩余时间能否完成动作。

**核心循环**

1. 发现跳台或落差
2. 判断可用动作时间
3. 输入特技并完成落地
4. 利用奖励准备下个路段

**设计取舍**

- 走平稳路线还是利用有特技机会的落差？
- 剩余腾空时间够再做一次，还是应准备落地？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 动作窗口位置 | 起跳瞬间输入强调地形预判；空中输入更强调剩余时间判断。 |
| 连续动作奖励 | 递增奖励鼓励多做一次，但必须让失败原因清楚可见。 |

**代表案例**

- **马力欧卡丁车8 豪华版**（Mario Kart 8 Deluxe）：在通过跳台或落差时及时按下特技输入，可获得跳跃加速；加速在落地时生效。
  - 观察要点：系统参考图：后车跟随前车，周围有气流效果；本图不展示漂移、起步或跳跃特技的输入过程。
  - 来源：[Nintendo-hosted guide / GameWith](https://www.nintendo.com/jp/ichikara/aabpa/index_en.html)
  - 图片出处：[游戏商店/官方页面](https://www.nintendo.com/jp/ichikara/aabpa/02_en.html)（原图：`https://images.loopyhop.com/gameplayatlas/89d6fbeab32d13fa9cfa30d3.avif`）
- **索尼克与全明星赛车：变形**（Sonic & All-Stars Racing Transformed Collection）：汽车或船跳起后可做方向特技，连续成功的空中翻滚可换取加速；飞行形态还支持近障碍特技。
  - 观察要点：系统参考图：车辆在起伏赛道上行驶；画面没有呈现漂移蓄力档位、倒计时输入或特技奖励结算。
  - 来源：[SEGA manual / third-party archive](https://manuzoid.com/manuals/AMBym-Sega%20Sonic%20%26%20All-Stars%20Racing%20Transformed%2010086620023%20User%20manual)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/212480/Sonic__AllStars_Racing_Transformed_Collection/)（原图：`https://images.loopyhop.com/gameplayatlas/f2cc3243b81e11cda4e39b9a.jpg`）

**对比**

马力欧卡丁车主要奖励起跳时的准确输入；索尼克允许在跳跃期间连续安排方向动作，增加了腾空时间的分配。

**组合建议**

组合提案：随机路线每次改变跳台和出口位置，玩家要临时判断哪次腾空值得做特技，哪次应该专心落地。

**相关机制**：空中调整车身，准备落地（`driving-air-balance`，驾驶）；漂移蓄力后释放加速（`driving-drift-boost`，驾驶）；跟在前车后借势超越（`driving-slipstream`，驾驶）；倒计时中踩准起步蓄力（`driving-start-charge`，驾驶）

**上手演练**

- 情境：教学原型有长、短两种跳台，做一次特技需要一段固定时间。
- 行动：玩家在长跳中先完成一次特技，再尝试第二次。
- 结果：第二次刚好完成，落地获得双份奖励；短跳不够做两次。
- 下一步：下次看到短跳，玩家改为只做一次。

**小原型**

- 范围：small；交互：solo
- 第一步：先用固定跳跃轨迹、两种滞空时间和一个特技按钮验证时机，无需真实车辆物理。
- 常见坑：动画时长和判定时长必须一致，否则动作看似完成却失败。
- 可观察的试玩问题：玩家是否会根据跳台长度主动减少或增加特技次数？

---

## 空中调整车身，准备落地 · `driving-air-balance`

> 腾空后仍能改变姿态，让车轮以合适角度接触下一段地面。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/driving-air-balance/
- 标签：precision, dexterity, risk

**规则**

载具离地后，玩家用前后倾或油门刹车等输入影响旋转。观察落地点的坡度，逐步把车身调到可接受的角度，再接地继续行驶。修正过头会造成新的倾斜，因而既要决定何时施力，也要决定何时停止。

**核心循环**

1. 起跳并观察落地坡度
2. 比较车身与地面角度
3. 输入修正并及时停手
4. 落地后准备下一次起伏

**设计取舍**

- 现在强力修正，还是等落点更清楚后轻微调整？
- 车身已接近目标角度，还应继续按住吗？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 姿态响应与惯性 | 响应快容易及时修正；惯性大需要提前停止输入。 |
| 落地容错范围 | 宽容范围帮助学习，窄范围使坡度判断和细小修正更重要。 |

**代表案例**

- **特技摩托：崛起**（Trials Rising）：腾空和落地都需要平衡车身。官方介绍中的双人摩托还要求两位玩家协调倾身，在长距离下落时把翻转后的车摆正。
  - 观察要点：系统参考图：摩托车以不同角度越过坡道与落差；此图未展示双人倾身输入或连续姿态修正。
  - 来源：[Official Ubisoft feature](https://news.ubisoft.com/en-us/article/4Br16FNvGgY2MtpWelZDIh/trials-rising-going-tandem-and-breaking-bones-abroad-e3-2018)
  - 图片出处：[游戏商店/官方页面](https://www.nintendo.com/us/store/products/trials-rising-standard-edition-switch/)（原图：`https://images.loopyhop.com/gameplayatlas/1c3feb6788c95913e666b1aa.avif`）
- **登山赛车2**（Hill Climb Racing 2）：油门与刹车在空中还会影响车身旋转，玩家利用这两个输入调整落地角度，避免在起伏地形上翻车。
  - 观察要点：系统参考图：官方带手机边框的画面展示空中车辆姿态与两侧踏板；单帧不能证明输入造成的旋转。
  - 来源：[Community controls wiki / Reddit](https://www.reddit.com/r/HillClimbRacing/wiki/hcr2/controls/)
  - 图片出处：[游戏商店/官方页面](https://fingersoft.com/games/hill-climb-racing-2/)（原图：`https://images.loopyhop.com/gameplayatlas/457911daf8049fd4ede766ea.webp`）

**对比**

特技摩托强调骑手倾身与车身平衡，双人模式还加入协调；登山赛车把空中旋转映射到已有的油门和刹车。

**组合建议**

组合提案：送货重量改变空中旋转速度，玩家在出发前选择多装货，或保留容易控制的车身；先只设轻、重两档。

**相关机制**：腾空做动作换取加速（`driving-air-stunt`，驾驶）；漂移蓄力后释放加速（`driving-drift-boost`，驾驶）；倒计时中踩准起步蓄力（`driving-start-charge`，驾驶）；跟在前车后借势超越（`driving-slipstream`，驾驶）

**上手演练**

- 情境：教学原型中，车头抬起，前方落地面却向下倾斜。
- 行动：玩家短按前倾输入，使车头转向坡面。
- 结果：车身接近坡面角度，停止输入后仍有少量旋转。
- 下一步：玩家提前停手并顺利落地，下一跳会更早考虑惯性。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个可旋转的矩形、固定抛物线和两种坡面，先测试输入与落地角度的关系。
- 常见坑：不要一开始同时加入复杂悬挂、损伤与多轮接触，先让姿态变化可预测。
- 可观察的试玩问题：失败后，玩家能否指出是修正太晚还是按得太久，并在下一次改善？

---
