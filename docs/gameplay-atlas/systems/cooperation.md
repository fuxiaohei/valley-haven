# 合作（cooperation）

> 多人协作与角色配合。

共 9 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 信息分开，靠描述拼起来 · `cooperation-split-information`

> 一人看现场，一人拿线索，只有讲清楚才能一起解决问题。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooperation-split-information/
- 标签：information, cooperation, timing

**规则**

把解题所需的信息分给不同玩家，并限制直接看对方画面。玩家描述图案、位置或状态，伙伴据此查规则并给指令；操作结果再成为下一轮交流的信息。

**核心循环**

1. 描述眼前的特征
2. 追问并对照线索
3. 执行约定的操作
4. 报告结果再处理下一项

**设计取舍**

- 先讲颜色、形状还是位置，哪一种最能排除歧义？
- 听到模糊指令时立即尝试，还是花时间复述确认？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 信息重叠 | 少量共同参照物帮助沟通，完全没有共同参照容易变成猜词。 |
| 错误代价 | 轻惩罚允许试探，重惩罚迫使双方先确认。 |

**代表案例**

- **保持通话，没人爆炸**（Keep Talking and Nobody Explodes）：拆弹者能看见炸弹，其他玩家持有手册却不能看炸弹，必须用语言把模块特征与处理规则对上。
  - 观察要点：观察倒计时、按钮与线缆模块：操作者必须把这些外观特征描述给看不到画面的伙伴。
  - 来源：[Official Steam store](https://store.steampowered.com/app/341800/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/341800/)（原图：`https://images.loopyhop.com/gameplayatlas/f78df19d755531b80f43da14.jpg`）
- **我们曾到此**（We Were Here）：两名玩家被分隔在城堡中，通过对讲机描述各自发现的线索，一起解开合作谜题。
  - 观察要点：房间里的彩窗、书本与图案提供了可以口述的线索；单张图不展示另一位玩家看到的内容。
  - 来源：[Official Steam store](https://store.steampowered.com/app/582500/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/582500/)（原图：`https://images.loopyhop.com/gameplayatlas/8dad894f8d346e89d42653d3.jpg`）

**对比**

前者让现场操作与规则查阅分工；后者让双方探索不同空间，再把线索拼起来。

**组合建议**

设计提案：一人看到古文字，一人拿到不完整词典；每解出一扇门，就补充双方下一轮能用的词。

**相关机制**：讨论、举证与集体投票（`cooperation-discussion-vote`，合作）；倒地救援与掩护（`cooperation-downed-revival`，合作）；隐藏身份与行为伪装（`cooperation-hidden-role`，合作）；共同操控一辆载具（`cooperation-shared-vehicle`，合作）

**上手演练**

- 情境：编辑示例：A看到三盏灯，B拿着“红蓝红对应左键”的纸条，双方不能互看。
- 行动：A报出灯的顺序，B复述一遍，再让A按左键。
- 结果：门打开，A告诉B成功，双方确认这套叫法有效。
- 下一步：下一门换成图形，他们先约定如何描述，再继续。

**小原型**

- 范围：small；交互：cooperative
- 第一步：先用两张互不相见的纸做三组符号谜题，一张画现场，一张写对应规则。
- 常见坑：谜题数量增加前，先排除只有作者才懂的描述；联网和语音不是第一版的必要条件。
- 可观察的试玩问题：交换角色后，陌生试玩者仍能通过追问完成一道题，并能说出误会发生在哪。

---

## 隐藏身份与行为伪装 · `cooperation-hidden-role`

> 目标不同的人混在一起，行动既要获利，也要经得起别人观察。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooperation-hidden-role/
- 标签：information, risk, cooperation

**规则**

暗中分配身份与胜利目标。部分玩家公开完成共同任务，破坏者利用相似的外观与行动混入其中；目击、失踪和任务变化提供可讨论的线索。

**核心循环**

1. 确认自己的秘密目标
2. 选择行动与同行者
3. 留下或发现行为线索
4. 根据怀疑调整下一步

**设计取舍**

- 独自行动效率高，却缺少证人；要不要找人同行？
- 现在出手收益大，还是先帮忙建立可信形象？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 身份差异 | 能力越多，可疑行为越难解释，入门负担也越重。 |
| 可观察信息 | 让行动留下部分线索，讨论才有依据；全公开则很难伪装。 |

**代表案例**

- **Among Us**（Among Us）：冒名顶替者可以假装做任务、制造破坏并消灭船员；船员通过完成任务或找出冒名顶替者获胜。
  - 观察要点：画面显示公共任务进度与紧急会议按钮；外观相似的角色站在同一区域，身份并未直接写在头上。
  - 来源：[Official Steam store](https://store.steampowered.com/app/945360/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/945360/)（原图：`https://images.loopyhop.com/gameplayatlas/058345927bc8e140b717eb8e.jpg`）
- **鹅鸭杀**（Goose Goose Duck）：鹅做任务并寻找鸭，鸭伪装和破坏；中立角色还有各自的秘密目标，因此异常行为不只指向一个阵营。
  - 观察要点：画面是角色被放逐的结果，左侧仍可见参与者列表；它展示投票的后果，不展示完整讨论。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1568590/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1568590/)（原图：`https://images.loopyhop.com/gameplayatlas/f30685e8d6735e7ff1c5be36.jpg`）

**对比**

《Among Us》的基础对立容易说明白；《鹅鸭杀》用中立目标增加“他为什么这样做”的解释空间。

**组合建议**

设计提案：把潜入路线做成公开行动记录，只隐藏每人真正要偷的物品，让绕路也能成为线索。

**相关机制**：讨论、举证与集体投票（`cooperation-discussion-vote`，合作）；倒地救援与掩护（`cooperation-downed-revival`，合作）；信息分开，靠描述拼起来（`cooperation-split-information`，合作）；暂时合作与背叛时机（`cooperation-temporary-alliance`，合作）

**上手演练**

- 情境：编辑示例：四人修三个设备，其中一人暗中想让维修失败。
- 行动：破坏者先帮忙修好一台，再趁独处把另一台关掉。
- 结果：队友发现设备停了，却只有“谁最后离开”的线索。
- 下一步：破坏者要解释行程；其他人决定跟踪谁，继续维修。

**小原型**

- 范围：small；交互：competitive
- 第一步：先做四张身份卡、三个任务标记和主持人记录行动的纸面回合。
- 常见坑：先验证伪装是否有可观察的破绽；过早加十几种身份会让所有异常都能被借口解释。
- 可观察的试玩问题：好人能依据一次具体行为提出怀疑，破坏者也至少有一次合理的伪装选择。

---

## 讨论、举证与集体投票 · `cooperation-discussion-vote`

> 把每个人只看到的一小段事实，变成一次全体承担后果的决定。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooperation-discussion-vote/
- 标签：information, cooperation, narrative

**规则**

事件触发讨论阶段，玩家依次陈述见闻、质疑矛盾，再投票决定怀疑对象或暂不行动。投票结果改变参与者或局势，余下玩家据此重新判断旧证词。

**核心循环**

1. 出现需要解释的事件
2. 交换见闻并追问矛盾
3. 投票承担选择后果
4. 回看证词再进入行动

**设计取舍**

- 证据不足时跟随多数，还是保留意见并解释原因？
- 先说最可疑的人，还是先报能被别人核对的时间地点？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 讨论时长 | 太短只能抢话，太长容易重复；应容纳一轮陈述和追问。 |
| 结果公开程度 | 公开身份让推理快速校正，隐藏身份让后续判断更不确定。 |

**代表案例**

- **Among Us**（Among Us）：发现尸体可以报告并开启讨论，也可召集紧急会议；玩家讨论怀疑对象，再投票将其逐出。
  - 观察要点：画面显示公共任务进度与紧急会议按钮；外观相似的角色站在同一区域，身份并未直接写在头上。
  - 来源：[Official Steam store](https://store.steampowered.com/app/945360/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/945360/)（原图：`https://images.loopyhop.com/gameplayatlas/058345927bc8e140b717eb8e.jpg`）
- **鹅鸭杀**（Goose Goose Duck）：鹅需要报告尸体、讨论并投票找出鸭；多种角色和中立目标使证词需要结合身份可能性解释。
  - 观察要点：画面是角色被放逐的结果，左侧仍可见参与者列表；它展示投票的后果，不展示完整讨论。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1568590/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1568590/)（原图：`https://images.loopyhop.com/gameplayatlas/f30685e8d6735e7ff1c5be36.jpg`）

**对比**

共同点是把私人见闻汇成集体决定；角色种类越多，讨论越需要区分“看到了什么”和“推测是什么”。

**组合建议**

设计提案：每人拿到案发现场的一角，先讨论再表决打开哪个证据箱，错误决定会消耗一次调查机会。

**相关机制**：隐藏身份与行为伪装（`cooperation-hidden-role`，合作）；信息分开，靠描述拼起来（`cooperation-split-information`，合作）；角色能力互补（`cooperation-complementary-abilities`，合作）；倒地救援与掩护（`cooperation-downed-revival`，合作）

**上手演练**

- 情境：编辑示例：四人中一人弄坏机器，A看到B离开机房，C看到D拿着工具。
- 行动：大家先确认先后顺序，发现D拿工具是在警报之后，于是把票投给B。
- 结果：B的身份揭晓，大家知道哪些推断可靠、哪些证词可能误导。
- 下一步：下一轮保留已确认的事实，再讨论新事件。

**小原型**

- 范围：small；交互：competitive
- 第一步：用四份不同证词、一个限时讨论和纸面投票，做三轮短案情。
- 常见坑：先让证据能改变投票；复杂发言权限、实时语音与房间匹配会掩盖基础讨论是否成立。
- 可观察的试玩问题：至少有一名试玩者因新证据改变原投票，并能说明是哪条信息改变了判断。

---

## 倒地救援与掩护 · `cooperation-downed-revival`

> 伙伴失去行动力后，队伍要拿眼前的安全换回一名战力。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooperation-downed-revival/
- 标签：cooperation, risk, timing

**规则**

生命耗尽先进入倒地状态，伙伴靠近并持续救援才能让其重新行动。救援会占用时间和位置，周围威胁仍在；救回的人恢复队伍能力，救援者倒下则会扩大危机。

**核心循环**

1. 伙伴倒地并发出提示
2. 清理威胁或安排掩护
3. 靠近并完成救援
4. 重整位置继续目标

**设计取舍**

- 先救人，还是先处理会打断救援的敌人？
- 把防御资源留给自己，还是现在花掉为救援争取时间？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 救援耗时 | 时间越长，掩护和选位置越重要。 |
| 倒地后的等待限制 | 有时限会催促救援，没有时限则允许先稳定局面。 |

**代表案例**

- **深岩银河**（Deep Rock Galactic）：队友必须贴近倒地矮人并按住互动键一段时间，完成后对方以部分生命恢复行动。
  - 观察要点：第一人称视角前方有一名队友，矿晶分布在洞穴通道旁；可观察协作场景，但画面没有展示倒地救援或各职业能力的完整配合。
  - 来源：[Official community wiki](https://deeprockgalactic.wiki.gg/wiki/Health)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/548430/)（原图：`https://images.loopyhop.com/gameplayatlas/e4a00a31581330fef2016e14.jpg`）
- **盗贼之海**（Sea of Thieves）：冒险模式中倒下的海盗短暂以灵魂状态等待队友救援，也可以选择献出灵魂前往幽灵船。
  - 观察要点：官方画面展示船体、船帆和甲板空间；这张舰船参考图不展示救援过程或具体岗位操作。
  - 来源：[Community wiki](https://seaofthieves.wiki.gg/wiki/Reviving)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1172620/)（原图：`https://images.loopyhop.com/gameplayatlas/57282c5f5db327e4a87a85c3.jpg`）

**对比**

《深岩银河》强调靠近并完成救援动作；《盗贼之海》还让倒地者决定等待队友还是转入死亡后的流程。

**组合建议**

设计提案：在掩体战里加入可拖动的倒地伙伴，先拖进安全处，再决定是否投入救援时间。

**相关机制**：隐藏身份与行为伪装（`cooperation-hidden-role`，合作）；共同操控一辆载具（`cooperation-shared-vehicle`，合作）；信息分开，靠描述拼起来（`cooperation-split-information`，合作）；分头就位，同步触发（`cooperation-synchronized-triggers`，合作）

**上手演练**

- 情境：编辑示例：A倒在门口，B还有一面只能挡三秒的护盾，救援需要两秒。
- 行动：B先开盾挡住门，再走到A身边持续救援。
- 结果：A起身，两人赶在护盾消失前退回房内。
- 下一步：下一波来前，他们调整站位，避免同时倒在门口。

**小原型**

- 范围：medium；交互：cooperative
- 第一步：先做同屏两人、一个移动威胁、倒地状态和可中断的两秒救援条。
- 常见坑：不要一开始就做完整射击和职业体系；先确保救援失败的原因能被看懂。
- 可观察的试玩问题：试玩者遇到危险救援时会先制造安全窗口，而不是每次无脑按住救援键。

---

## 共同操控一辆载具 · `cooperation-shared-vehicle`

> 同一艘船的转向、防守与维修都要人做，队员必须不断商量谁先忙什么。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooperation-shared-vehicle/
- 标签：cooperation, planning, timing

**规则**

多名玩家共享载具的移动与损伤状态，但不同功能需要分别操作。岗位数量或突发任务超过人手时，玩家必须换岗；一个岗位的决定会改变其他岗位面对的局面。

**核心循环**

1. 观察航路与危险
2. 分配眼下的岗位
3. 操作并报告变化
4. 遇到新情况换岗

**设计取舍**

- 继续驾驶绕开危险，还是离开驾驶位先修漏水？
- 让熟练的人固定岗位，还是交换岗位应对离谁更近的急事？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 岗位与人数之比 | 岗位多于玩家才能产生换岗取舍，太多则容易顾不过来。 |
| 换岗距离 | 距离越远，提前沟通和安排顺路任务越重要。 |

**代表案例**

- **危险时空的恋人**（Lovers in a Dangerous Spacetime）：玩家在同一艘飞船里奔跑，分别操控炮台、激光、护盾与推进器，需要协调各站位。
  - 观察要点：观察船内分散的驾驶、炮台与护盾站位，以及站位之间的梯子；换岗本身就要移动。
  - 来源：[Official Steam store](https://store.steampowered.com/app/252110/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/252110/)（原图：`https://images.loopyhop.com/gameplayatlas/57f909f92d582beb9e3e6276.jpg`）
- **盗贼之海**（Sea of Thieves）：船员需要分担掌舵、导航、调帆和战斗准备，船受损后还要修理和舀水。
  - 观察要点：官方画面展示船体、船帆和甲板空间；这张舰船参考图不展示救援过程或具体岗位操作。
  - 来源：[Official getting-started guide](https://www.seaofthieves.com/getting-started)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1172620/)（原图：`https://images.loopyhop.com/gameplayatlas/57282c5f5db327e4a87a85c3.jpg`）

**对比**

前者把岗位放在紧凑的侧面剖视图里；后者把工作分散在可走动的船上，航海与抢修互相抢人手。

**组合建议**

设计提案：让玩家自己摆放潜艇岗位；最短通道能缩短换岗时间，却可能把危险集中在一起。

**相关机制**：角色能力互补（`cooperation-complementary-abilities`，合作）；倒地救援与掩护（`cooperation-downed-revival`，合作）；信息分开，靠描述拼起来（`cooperation-split-information`，合作）；分头就位，同步触发（`cooperation-synchronized-triggers`，合作）

**上手演练**

- 情境：编辑示例：两人驾驶一艘有驾驶、炮台、维修三个岗位的船，前方有岩石，右侧开始漏水。
- 行动：A留在驾驶位绕石头，B放弃开炮去堵漏。
- 结果：船保住速度和生命，但敌人暂时没有受到攻击。
- 下一步：漏水停止后B回到炮台，A报出下一次转向。

**小原型**

- 范围：medium；交互：cooperative
- 第一步：先做同屏二维小船、两个角色和三个按钮岗位：移动、防守、维修。
- 常见坑：真实海洋、复杂船体和联网同步都先放后；第一版只验证岗位之间是否互相需要。
- 可观察的试玩问题：两个试玩者会主动喊换岗，并能说清一次没人操作某岗位造成的后果。

---

## 身体连接与互相借力 · `cooperation-physical-tether`

> 绳子把两人的移动连在一起，伙伴既能拉你上去，也会被你拖下去。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooperation-physical-tether/
- 标签：cooperation, spatial, dexterity

**规则**

角色之间有长度受限的物理连接，超过距离会产生牵拉。玩家协调站位、起跳和支撑，用连接把一个人的移动传给另一个人；失误也会沿连接影响全队。

**核心循环**

1. 观察平台与绳长
2. 约定谁固定谁移动
3. 同步起跳或借力摆荡
4. 落稳后交换职责

**设计取舍**

- 一起跳容易互相干扰，要不要让一人先站稳当支点？
- 抢救正在掉落的伙伴，还是先稳住自己避免两人一起掉？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 连接长度 | 短绳要求贴近配合，长绳给摆荡空间也更难预判。 |
| 失误回退距离 | 回退太远会把练习变成重复赶路，应匹配操作难度。 |

**代表案例**

- **面包和年糕**（Bread & Fred）：两只企鹅连接在一起，一人固定在地面或短暂抓墙，让另一人利用摆荡动量跨过更远距离。
  - 观察要点：两只企鹅站在同一小平台上，身体之间连着绳子；四周落差让下一次跳跃需要考虑伙伴位置。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1607680/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1607680/)（原图：`https://images.loopyhop.com/gameplayatlas/bc400b0720963089aaec1d11.jpg`）
- **Chained Together**（Chained Together）：玩家被模拟的链条连在一起攀登，链条可以绕过平台，位置与跳跃必须相互协调。
  - 观察要点：四名角色被一条实体链条连接，画面还有拉拽提示；这是连接关系参考，不是完整攀爬演示。
  - 来源：[Official Steam store](https://store.steampowered.com/app/2567870/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/2567870/)（原图：`https://images.loopyhop.com/gameplayatlas/3d2679067029bbd0349f0735.jpg`）

**对比**

《面包和年糕》突出一人固定、一人摆荡；《Chained Together》还要考虑三维平台如何挡住或改变链条路径。

**组合建议**

设计提案：把抓钩锚点换成另一个玩家；先只做二维固定绳长，观察双方能否一起找到摆荡节奏。

**相关机制**：分头就位，同步触发（`cooperation-synchronized-triggers`，合作）；角色能力互补（`cooperation-complementary-abilities`，合作）；讨论、举证与集体投票（`cooperation-discussion-vote`，合作）；倒地救援与掩护（`cooperation-downed-revival`，合作）

**上手演练**

- 情境：编辑示例：两人被三米绳连接，B够不到对面平台，A身后有安全地面。
- 行动：A后退固定，B走下边缘摆荡，接近最高点时跳向平台。
- 结果：B落稳后绳子绷紧，变成A接下来借力的支点。
- 下一步：两人交换职责，把同样的方法用到下一个缺口。

**小原型**

- 范围：medium；交互：cooperative
- 第一步：先做二维两人、三个平台、一条固定长度绳和明确的固定动作，只支持本机双人。
- 常见坑：先避免绳子缠绕与三维碰撞；物理失控或联网延迟会让失败难以归因。
- 可观察的试玩问题：试玩者能预测谁会被拉动，并在失败后主动改变支点或起跳顺序。

---

## 分头就位，同步触发 · `cooperation-synchronized-triggers`

> 两处开关必须同时满足，走到位置之后还得对上行动时机。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooperation-synchronized-triggers/
- 标签：cooperation, timing, spatial

**规则**

目标由分散的多个条件共同开启，单人无法在同一时刻满足全部条件。玩家先分路到位，再确认准备状态，通过倒数、信号或持续按住来形成重叠的有效时间。

**核心循环**

1. 找到需要同时满足的条件
2. 分头到达各自位置
3. 确认准备并同步执行
4. 检查结果再进入下一段

**设计取舍**

- 我先按住等伙伴，还是等双方准备好再倒数？
- 谁去更难到达的位置，谁负责最后发出信号？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 允许重叠时间 | 窗口宽适合交流解谜，窗口窄更考验默契与操作。 |
| 等待期间的压力 | 安全等待便于商量，持续危险会要求更好的到达顺序。 |

**代表案例**

- **传送门2**（Portal 2）：合作测试室里有需要同时使用的断路开关，计时标记可帮助双方把动作对齐。
  - 观察要点：测试室中可见传送门、平台和能量设施；系统参考图，没有展示双方同步按开关的过程。
  - 来源：[Community wiki](https://theportalwiki.com/wiki/Portal_2_Co-op_Course_1_Chamber_6)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/620/)（原图：`https://images.loopyhop.com/gameplayatlas/90208b507794e4ad17e2a940.jpg`）
- **Among Us**（Among Us）：反应堆熔毁破坏需要至少两名玩家在不同手掌扫描器上同时按住，单人不能依次处理完。
  - 观察要点：画面显示公共任务进度与紧急会议按钮；外观相似的角色站在同一区域，身份并未直接写在头上。
  - 来源：[Community wiki](https://among-us.fandom.com/wiki/Reactor_Meltdown)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/945360/)（原图：`https://images.loopyhop.com/gameplayatlas/058345927bc8e140b717eb8e.jpg`）

**对比**

《传送门2》把同步做成解谜步骤；《Among Us》把同步救急放入存在隐藏敌人的局面。

**组合建议**

设计提案：两人通过不同传送门到达两端开关，先安排路线，再用共同倒数开启出口。

**相关机制**：倒地救援与掩护（`cooperation-downed-revival`，合作）；身体连接与互相借力（`cooperation-physical-tether`，合作）；共同操控一辆载具（`cooperation-shared-vehicle`，合作）；信息分开，靠描述拼起来（`cooperation-split-information`，合作）

**上手演练**

- 情境：编辑示例：房间两端各有一块踏板，两块同时踩住两秒才开门。
- 行动：A先到左边并报告就位，B绕过障碍到右边，再一起数到三。
- 结果：两人踩住后门亮绿灯；B提前离开则进度归零。
- 下一步：成功后交换路线，面对下一组距离不同的踏板。

**小原型**

- 范围：small；交互：cooperative
- 第一步：先做同屏两个可移动方块、两块踏板和一个显示重叠时间的门。
- 常见坑：先让失败原因可见；新增机关种类之前，要分清是没到位、没同时按，还是保持时间不够。
- 可观察的试玩问题：试玩者第一次失败后能指出缺少哪个条件，并用倒数或等待成功一次。

---

## 角色能力互补 · `cooperation-complementary-abilities`

> 每个人擅长不同事情，搭配顺序比谁单独最强更重要。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooperation-complementary-abilities/
- 标签：cooperation, planning, creativity

**规则**

把解决障碍所需的工具分给不同角色，并让一种能力创造另一种能力可以利用的条件。玩家识别瓶颈、决定谁先行动，再用配合后的结果推进；下一种障碍会改变主导者。

**核心循环**

1. 识别眼前需要的能力
2. 安排谁先创造条件
3. 伙伴接着发挥特长
4. 通过障碍并重新分工

**设计取舍**

- 用我的能力直接尝试，还是先给伙伴创造更稳的条件？
- 队伍缺照明、通路还是防守，先补哪个短板？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 能力依赖程度 | 完全独立容易各玩各的，完全依赖又会让一人掉队就卡死。 |
| 角色轮流主导 | 不同障碍轮流需要不同角色，可避免一个人长期只当跟班。 |

**代表案例**

- **深岩银河**（Deep Rock Galactic）：侦察兵用照明弹和抓钩探路，钻机手改变地形，枪手与工程师提供不同防守工具；官方明确鼓励合用工具组。
  - 观察要点：第一人称视角前方有一名队友，矿晶分布在洞穴通道旁；可观察协作场景，但画面没有展示倒地救援或各职业能力的完整配合。
  - 来源：[Official Steam store](https://store.steampowered.com/app/548430/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/548430/)（原图：`https://images.loopyhop.com/gameplayatlas/e4a00a31581330fef2016e14.jpg`）
- **三位一体2**（Trine 2）：法师召唤箱子与木板，骑士处理正面障碍，盗贼使用绳索和弓箭；玩家可单人切换或多人分别操作。
  - 观察要点：观察左侧角色与右侧巨蛙形成的横向障碍；这是关卡环境参考，并未同时展示三种角色能力。
  - 来源：[Official Steam store](https://store.steampowered.com/app/35720/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/35720/)（原图：`https://images.loopyhop.com/gameplayatlas/c5ae093f3f5bef07f97229c4.jpg`）

**对比**

《深岩银河》把分工放在探索、地形与战斗里；《三位一体2》更集中于同一屏障碍的不同解法。

**组合建议**

设计提案：一人能搭临时桥，一人能穿过窄缝；窄缝后的开关能固定桥，让两种能力形成前后衔接。

**相关机制**：共同操控一辆载具（`cooperation-shared-vehicle`，合作）；讨论、举证与集体投票（`cooperation-discussion-vote`，合作）；倒地救援与掩护（`cooperation-downed-revival`，合作）；隐藏身份与行为伪装（`cooperation-hidden-role`，合作）

**上手演练**

- 情境：编辑示例：A能放一个箱子，B能跳两格，前方有三格高墙。
- 行动：A把箱子放在墙边，B踩箱跳上去，拉下绳梯。
- 结果：A沿绳梯上去，两人都通过，箱子还留在原地。
- 下一步：下一个障碍需要B先探路，再由A补上通道。

**小原型**

- 范围：medium；交互：cooperative
- 第一步：先做两名同屏角色，每人只有一种专属能力，用三个固定障碍交替要求他们先行动。
- 常见坑：先验证互相需要又都能操作；职业树、装备和大量技能会让配合原因难以看清。
- 可观察的试玩问题：每人都至少主导一次解法，并能说出伙伴的能力帮自己做到了什么。

---

## 暂时合作与背叛时机 · `cooperation-temporary-alliance`

> 眼前需要彼此，最后却只想自己赢：每次合作都要重新判断是否可信。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooperation-temporary-alliance/
- 标签：cooperation, risk, economy

**规则**

玩家有独立得分目标，也有共同危险或共同对手。帮助他人能带来眼前收益，却可能壮大竞争者；承诺不保证执行，玩家根据行动、筹码和剩余机会决定继续合作、退出或背叛。

**核心循环**

1. 发现暂时共同的利益
2. 商量并投入有限帮助
3. 观察对方是否兑现
4. 继续、退出或转而竞争

**设计取舍**

- 先帮别人压制领先者，会不会只是把新对手扶到第一？
- 现在背叛能拿更多，但后面还需要对方一起过险关吗？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 共同危险强度 | 危险太弱没人需要合作，太强则背叛几乎没有空间。 |
| 合作收益与个人收益 | 合作有真实好处，背叛也有机会成本，双方才需要判断。 |

**代表案例**

- **阿门罗**（Armello）：玩家用卡牌、计谋和行动争夺王位；官方把背叛、破裂的联盟和空头承诺列为对局体验的一部分。
  - 观察要点：观察中央王宫、左侧手牌和底部资源：竞争围绕共同棋盘展开；画面无法证明一次口头联盟。
  - 来源：[Official Steam store](https://store.steampowered.com/app/290340/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/290340/)（原图：`https://images.loopyhop.com/gameplayatlas/32774807ca9b00236693d504.jpg`）
- **冒险公社**（Journey of Greed）：四名冒险者竞争金币，要不断选择继续还是带财物撤退，以及与他人合作还是背后出手。
  - 观察要点：观察卡牌文字中对自己、右侧玩家和所有玩家的不同作用；这是套牌界面，不是一次完整背叛的过程。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1032790/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1032790/)（原图：`https://images.loopyhop.com/gameplayatlas/fb8b2a4a1497252e857aea05.jpg`）

**对比**

《阿门罗》围绕王位形成临时利益；《冒险公社》把合作判断与是否继续冒险、何时带钱离开绑在一起。

**组合建议**

设计提案：商队成员共同出资修桥，但各自交货拿分；先约定谁出多少，再观察有人会不会搭便车或临时抢单。

**相关机制**：倒地救援与掩护（`cooperation-downed-revival`，合作）；隐藏身份与行为伪装（`cooperation-hidden-role`，合作）；竞拍与止损报价（`commerce-auction-bidding`，商业与贸易）；债务与现金流压力（`commerce-debt-pressure`，商业与贸易）

**上手演练**

- 情境：编辑示例：三人各有五枚金币，过桥要合付三枚，桥后奖励按到达顺序分配。
- 行动：A与B各承诺出一枚，C同意补最后一枚；A也可临时不付，把压力推给别人。
- 结果：这次三人都付款过桥，但B看到A犹豫，下轮不愿先垫钱。
- 下一步：下一座桥前重新谈条件，既看现有金币，也看上次有没有守约。

**小原型**

- 范围：small；交互：competitive
- 第一步：先用三人纸面竞分、三轮共同费用和不强制执行的口头约定，测合作是否会自然出现。
- 常见坑：别先做自动谈判AI或复杂外交条约；先找到合作和背叛各有合理时机的收益结构。
- 可观察的试玩问题：同一组试玩者至少有一次主动合作，也有一次因局势变化拒绝合作，并能解释原因。

---
