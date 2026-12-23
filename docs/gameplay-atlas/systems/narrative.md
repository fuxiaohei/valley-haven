# 叙事（narrative）

> 叙事选择与故事推进。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 在回答窗口关闭前表态 · `narrative-timed-response`

> 还没想好也会继续，犹豫本身消耗说话机会。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/narrative-timed-response/
- 标签：timing, narrative, risk

**规则**

对话出现可选回应，同时给出有限的作答窗口。玩家必须在窗口关闭前选定态度；超时后系统按预先写好的默认回应继续，而不是一直等候。本条关注选择截止时间，默认回应可以是沉默，但不等同于所有沉默玩法。

**核心循环**

1. 听清眼前的问题
2. 在有限时间内比较回应
3. 选择一句话或接受超时结果
4. 面对对方的新反应

**设计取舍**

- 先选稳妥答复，还是冒着错过窗口的风险多想一下？
- 当前信息不够时，要不要先表态承担承诺？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 作答窗口长度 | 更短会增加临场压力；至少应让玩家读完选项，并允许调整阅读时间。 |
| 超时结果 | 明确的默认回应让犹豫成为可理解的后果；隐蔽的随机结果容易显得不公平。 |

**代表案例**

- **行尸走肉：第二季**（The Walking Dead: Season Two）：许多对话选择有收缩的时间条；玩家要在限定窗口内从回应中选择，之后承担故事反应。
  - 观察要点：系统参考图：角色在危险场景中伸手；这张图没有显示对话选项或倒计时。
  - 来源：[Official Xbox game manual — Telltale](https://dlassets-ssl.xboxlive.com/public/content/243b02b9-fbcc-41de-85d3-72e532bd24b6/GameManual/40c0590a-e48c-4c91-8273-0833b769a33b/en-AE/index.html)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/261030/)（原图：`https://images.loopyhop.com/gameplayatlas/37467ec881e6cd5e2ae0af21.jpg`）
- **狼奔豕突**（Oxenfree）：回应提示不会一直等玩家；忽略提示会使 Alex 给出默认回应或保持沉默，谈话继续推进。
  - 观察要点：系统参考图：角色上方同时出现多个对话气泡选项。
  - 来源：[Official Netflix Games support](https://games-netflix.helpshift.com/hc/en/31-oxenfree/faq/1201-what-happens-if-i-ignore-a-conversation-prompt/)
  - 图片出处：[游戏商店/官方页面](https://www.androidcentral.com/tune-your-radio-terror-oxenfree-android)（原图：`https://images.loopyhop.com/gameplayatlas/caa9cb5cddafe31694f11cb7.jpg`）

**对比**

行尸走肉用明显的倒计时强调决断；Oxenfree 把机会放进持续进行的谈话里。

**组合建议**

组合提案：商人只短暂保留一份委托报价；玩家要在回应窗口内核对库存并决定是否承诺交付。

**相关机制**：在对方说完前介入（`narrative-conversation-intervention`，叙事）；选择不回答，让对方继续（`narrative-deliberate-silence`，叙事）；讨价还价（`commerce-haggling`，商业与贸易）；用身份和经历打开额外话题（`narrative-background-dialogue-access`，叙事）

**上手演练**

- 情境：渡口管理员问是否替一位旅客担保，只给六秒回应。
- 行动：玩家没查完介绍，先选择“我担保”。
- 结果：旅客获准上船，担保责任也记在玩家身上。
- 下一步：下一段问话出现时，玩家要决定是否继续维护此前说法。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个问题、三句回应、一个可调整时长的倒计时和一条超时分支。
- 常见坑：同时出现长字幕和短倒计时，会把阅读速度误当成决策能力。
- 可观察的试玩问题：玩家能否说明是主动选了立场，还是根本没来得及读懂？

---

## 选择不回答，让对方继续 · `narrative-deliberate-silence`

> 不提供信息也是一种回应，但未必能避免后果。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/narrative-deliberate-silence/
- 标签：information, narrative, risk

**规则**

在对话中保留明确的不回答路径。玩家可以拒绝透露立场，让对方继续说、自行猜测或改变问题；系统要为沉默写出有意义的反馈，而非把它当成漏按按钮。即使没有倒计时，这个规则也可以成立。

**核心循环**

1. 判断是否愿意透露立场
2. 回答或保持沉默
3. 观察对方如何理解
4. 决定继续隐瞒还是开口

**设计取舍**

- 不撒谎也不坦白，是否值得承受对方的不信任？
- 先让对方说出更多，还是及时澄清误会？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 沉默反馈的明确程度 | 让角色追问或移开话题，可表明游戏确实接收到了这个选择。 |
| 沉默能保留多少信息 | 若每次沉默都被准确猜中，隐藏信息就失去作用。 |

**代表案例**

- **行尸走肉：第二季**（The Walking Dead: Season Two）：对话中以省略号提供沉默选项；官方说明明确把“说什么或不说什么”都视为影响故事的选择。
  - 观察要点：系统参考图：角色在危险场景中伸手；这张图没有显示对话选项或倒计时。
  - 来源：[Official Xbox game manual — Telltale](https://dlassets-ssl.xboxlive.com/public/content/243b02b9-fbcc-41de-85d3-72e532bd24b6/GameManual/40c0590a-e48c-4c91-8273-0833b769a33b/en-AE/index.html)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/261030/)（原图：`https://images.loopyhop.com/gameplayatlas/37467ec881e6cd5e2ae0af21.jpg`）
- **狼奔豕突**（Oxenfree）：玩家可以忽略对话提示；Alex 的沉默或默认回应会影响角色互动，而不会暂停整段谈话。
  - 观察要点：系统参考图：角色上方同时出现多个对话气泡选项。
  - 来源：[Official Netflix Games support](https://games-netflix.helpshift.com/hc/en/31-oxenfree/faq/1201-what-happens-if-i-ignore-a-conversation-prompt/)
  - 图片出处：[游戏商店/官方页面](https://www.androidcentral.com/tune-your-radio-terror-oxenfree-android)（原图：`https://images.loopyhop.com/gameplayatlas/caa9cb5cddafe31694f11cb7.jpg`）

**对比**

行尸走肉把沉默摆成一个可选回答；Oxenfree 也允许玩家通过不介入来表达。

**组合建议**

组合提案：伪装潜入时，回答能证明身份，也可能暴露知识漏洞；沉默能少说错话，却会让守卫提高警惕。

**相关机制**：用身份和经历打开额外话题（`narrative-background-dialogue-access`，叙事）；在对方说完前介入（`narrative-conversation-intervention`，叙事）；拿证据反驳某一句话（`narrative-evidence-rebuttal`，叙事）；换一个角色承接前面的后果（`narrative-perspective-handoff`，叙事）

**上手演练**

- 情境：同伴问是谁打开了仓库门，玩家知道答案。
- 行动：玩家选择沉默，让同伴继续分析。
- 结果：同伴没拿到名字，但开始怀疑玩家有所隐瞒。
- 下一步：下一次追问更直接，玩家重新衡量保密的代价。

**小原型**

- 范围：small；交互：solo
- 第一步：写两次连续问话，为回答、撒谎、沉默分别保留一条可见反应。
- 常见坑：不要把沉默统一写成“坏回答”，否则它只是一个陷阱按钮。
- 可观察的试玩问题：玩家是否能预测沉默保护了什么、又损失了什么？

---

## 拿证据反驳某一句话 · `narrative-evidence-rebuttal`

> 不是猜凶手，而是指出这句话与哪条事实冲突。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/narrative-evidence-rebuttal/
- 标签：information, narrative, discovery

**规则**

对方给出一组可以逐句审视的陈述，玩家将某份证据对应到其中一句。只有证据内容与该陈述确实冲突时，质询才推进；成功后证词被补充或改写，产生下一处可检查的矛盾。

**核心循环**

1. 阅读一段陈述
2. 比较证据里的事实
3. 在矛盾处出示证据
4. 检查更新后的说法

**设计取舍**

- 已经找到明确矛盾就反驳，还是先追问补齐上下文？
- 两份证据都相关时，哪份能直接推翻这句话？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 证据与陈述的对应范围 | 一份证据可反驳多个合理陈述，会减少“只认作者指定句”的挫败感。 |
| 错误质询成本 | 轻罚鼓励验证假设；重罚要求更清楚的文字与复查机会。 |

**代表案例**

- **逆转裁判123 成步堂精选集**（Phoenix Wright: Ace Attorney Trilogy）：盘问时玩家可以追问证人，并对相应证词出示法庭记录中的证据，揭露其中的矛盾。
  - 观察要点：系统参考图：法庭场景中可见角色发言与证据记录入口；没有展示提交证据的完整过程。
  - 来源：[Community wiki — Ace Attorney Wiki](https://aceattorney.fandom.com/wiki/Trial)
  - 图片出处：[游戏商店/官方页面](https://minireview.io/adventure/ace-attorney-trilogy)（原图：`https://images.loopyhop.com/gameplayatlas/d35aa65a6e39acf95bac0573.jpg`）
- **弹丸论破：希望的学园与绝望的高中生**（Danganronpa: Trigger Happy Havoc）：学级裁判把调查所得证据变成言弹；玩家选用匹配证据，在辩论中的矛盾陈述上进行反驳。
  - 观察要点：系统参考图：字母选择小游戏与倒计时可见；这张图没有展示用证据反驳的操作。
  - 来源：[Community wiki — Danganronpa Wiki](https://danganronpa.fandom.com/wiki/Truth_Bullets)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413410/)（原图：`https://images.loopyhop.com/gameplayatlas/4384089266df9a87c39157f1.jpg`）

**对比**

逆转裁判强调逐句选择与出示；弹丸论破还把证据匹配放进持续滚动的辩论操作中。

**组合建议**

组合提案：未鉴定的物证只有模糊描述；花资源化验后出现精确时间或材质，才能推翻更具体的证词。

**相关机制**：用身份和经历打开额外话题（`narrative-background-dialogue-access`，叙事）；在对方说完前介入（`narrative-conversation-intervention`，叙事）；选择不回答，让对方继续（`narrative-deliberate-silence`，叙事）；重过同一段时间，换一种事件顺序（`narrative-loop-event-schedule`，叙事）

**上手演练**

- 情境：证人说八点听到了钟声，记录表明钟在七点半停摆。
- 行动：玩家对“八点响钟”这句出示维修记录。
- 结果：证人改口说时间来自墙上的电子屏。
- 下一步：玩家再检查电子屏的位置，寻找新的矛盾。

**小原型**

- 范围：small；交互：solo
- 第一步：做三句证词、三张证据卡和一次改口，不先写完整案件。
- 常见坑：相关不等于矛盾；需要说明证据如何否定陈述，避免猜作者意图。
- 可观察的试玩问题：玩家能否不用穷举，就用自己的话解释这一对为什么冲突？

---

## 把早先的选择留到后来结算 · `narrative-delayed-choice-consequences`

> 眼前没有立即奖惩，后面的场景却记得你做过什么。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/narrative-delayed-choice-consequences/
- 标签：narrative, planning, time

**规则**

玩家在当前事件中做决定，系统保存具体事实，例如答应过谁或让谁留下。经过其他事件后，后续场景读取这些事实，改变可用帮助、角色处境或回应。重点是跨事件的因果回响，而非只加减好感数值。

**核心循环**

1. 作出当前选择
2. 带着记录继续经历事件
3. 在后来的场景遇到回响
4. 依据新局面再次决策

**设计取舍**

- 接受眼前的便利，还是保护暂时看不到回报的承诺？
- 发现过去选择的代价后，要坚持还是尝试补救？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 回响间隔 | 间隔越长越需要角色、物件或台词提醒因果，避免玩家忘记。 |
| 保存的事实数量 | 少量能互相影响的事实更容易验证；大量分支组合会迅速增加写作和测试负担。 |

**代表案例**

- **行尸走肉：第二季**（The Walking Dead: Season Two）：第二季可以受到第一季及 400 Days 中决定的影响，把较早的选择带入后续故事。
  - 观察要点：系统参考图：角色在危险场景中伸手；这张图没有显示对话选项或倒计时。
  - 来源：[Official store — Telltale / Skybound](https://store.steampowered.com/app/261030/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/261030/)（原图：`https://images.loopyhop.com/gameplayatlas/37467ec881e6cd5e2ae0af21.jpg`）
- **隐迹渐现**（Pentiment）：玩家作出的调查与社区选择会留下长期影响；故事跨越多年，让后来的人与环境呈现早先决定的后果。
  - 观察要点：系统参考图：室内多人对话场景可见；时间安排与背景技能判定没有显示。
  - 来源：[Official developer site — Obsidian](https://pentiment.obsidian.net/)
  - 图片出处：[游戏商店/官方页面](https://limitedrungames.com/products/switch-limited-run-229-pentiment)（原图：`https://images.loopyhop.com/gameplayatlas/35140f1879a28cefe39ed635.webp`）

**对比**

行尸走肉强调章节和作品之间的选择继承；Pentiment 用多年后的社区变化拉长回响距离。

**组合建议**

组合提案：村民请求占用一块地种果树；多年后它可能提供食物，也会让原本想建广场的人记起这次让地决定。

**相关机制**：用身份和经历打开额外话题（`narrative-background-dialogue-access`，叙事）；把有限时段分给不同线索（`narrative-investigation-time-slots`，叙事）；换一个角色承接前面的后果（`narrative-perspective-handoff`，叙事）；播种与生长照料（`farming-growth-care`，种植与畜牧）

**上手演练**

- 情境：玩家决定把空房借给外来工，暂时没有奖励。
- 行动：几段事件后，村里需要有人修理水车。
- 结果：留下的工人愿意帮忙，但原来的候租人提出抱怨。
- 下一步：玩家决定如何分配修好后的用水权。

**小原型**

- 范围：medium；交互：solo
- 第一步：只保存一个承诺，让两个后续场景读它；准备完整的两条结果。
- 常见坑：只显示“某人会记住”却没有后续变化，会削弱玩家对选择的信任。
- 可观察的试玩问题：回响发生时，玩家能否想起原选择，并理解中间的因果？

---

## 把有限时段分给不同线索 · `narrative-investigation-time-slots`

> 查这一条线索，就暂时放下另一条。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/narrative-investigation-time-slots/
- 标签：planning, time, information

**规则**

调查行动消耗游戏内时间，人物和事件也有出现时段。玩家根据预期收益安排访问、交谈和等待；到达新时段后，能见的人或剩余机会发生变化。它关注调查顺序与机会成本，不要求玩家现实中快速阅读。

**核心循环**

1. 查看线索与可用时段
2. 选择一次调查或等待
3. 获得信息并推进时钟
4. 按新的日程重新排优先级

**设计取舍**

- 先查把握较大的线索，还是赶在人物离开前问一个不确定问题？
- 等关键人物出现，还是用这段时间调查别处？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 行动消耗的粒度 | 整段时段易读；细分分钟更灵活，但需要更好的日程提示。 |
| 错过机会能否重来 | 隔天再来会减轻焦虑；永久错过则需要提前提醒。 |

**代表案例**

- **隐迹渐现**（Pentiment）：部分调查行动会推进到后续时段，玩家无法在一次调查中完成所有事情，必须挑选要追的线索。
  - 观察要点：系统参考图：室内多人对话场景可见；时间安排与背景技能判定没有显示。
  - 来源：[Community wiki — Pentiment Wiki](https://pentiment.fandom.com/wiki/Time)
  - 图片出处：[游戏商店/官方页面](https://limitedrungames.com/products/switch-limited-run-229-pentiment)（原图：`https://images.loopyhop.com/gameplayatlas/35140f1879a28cefe39ed635.webp`）
- **极乐迪斯科**（Disco Elysium）：交谈、阅读和特定事件推进游戏时间，人物有各自日程；走动本身通常不消耗时间，安排问话比操作速度更重要。
  - 观察要点：沿用已有资料中的系统参考图，帮助辨认作品；本条的对话或事件规则以文字来源为准。
  - 来源：[Community wiki — Disco Elysium Wiki](https://discoelysium.wiki.gg/wiki/Time)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/632470/)（原图：`https://images.loopyhop.com/gameplayatlas/bf7db5548173f5ddca2fdc12.jpg`）

**对比**

Pentiment 的阶段限制会迫使玩家舍弃线索；Disco Elysium 更强调一天内的时间推进与人物可用时段，不能把所有任务都当成硬截止。

**组合建议**

组合提案：先实地走通路线才能建立快速旅行节点；减少之后的路程耗时，就能在同一天多安排一次访谈。

**相关机制**：用身份和经历打开额外话题（`narrative-background-dialogue-access`，叙事）；把早先的选择留到后来结算（`narrative-delayed-choice-consequences`，叙事）；重过同一段时间，换一种事件顺序（`narrative-loop-event-schedule`，叙事）；换一个角色承接前面的后果（`narrative-perspective-handoff`，叙事）

**上手演练**

- 情境：下午只剩两个时段，能验物证、访证人或参加集会。
- 行动：玩家先访即将离开的证人，再去集会。
- 结果：拿到一段证词，但物证当天来不及检验。
- 下一步：第二天需要决定先验证证词，还是追新线索。

**小原型**

- 范围：small；交互：solo
- 第一步：做三个地点、四个行动和两个时段，提前显示每项行动是否推进时间。
- 常见坑：不要在玩家刚读完一大段文字后，才突然告知时间已经耗尽。
- 可观察的试玩问题：玩家是在衡量线索价值，还是因为不懂计时规则而反复读档？

---

## 用身份和经历打开额外话题 · `narrative-background-dialogue-access`

> 同一个问题，不同经历的人能提出不同回答。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/narrative-background-dialogue-access/
- 标签：narrative, information, planning

**规则**

玩家的职业、经历或已经取得的身份标签决定哪些话题可用。满足条件便能看到额外问题或解决办法；这些选项仍可能有取舍，不保证必定说服对方。这里判断“有没有这段经历”，与掷骰决定说服成功不同。

**核心循环**

1. 建立角色的经历或身份
2. 遇到相关人物与问题
3. 选择由经历打开的话题
4. 利用回应决定下一条路

**设计取舍**

- 使用专业身份争取解释权，还是避免暴露自己所属的群体？
- 熟悉的回答未必合适，是否改用普通人也能选择的问法？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 身份标签的数量 | 少量清楚的标签易于预期；过多交叉条件容易让玩家看不懂选项为何出现。 |
| 专属选项的优势 | 提供不同视角比永远给出最优解更能保留角色选择。 |

**代表案例**

- **隐迹渐现**（Pentiment）：开头选择的学业、旅行和生活背景会影响可用对话；某些知识让 Andreas 能提出其他背景下没有的回应。
  - 观察要点：系统参考图：室内多人对话场景可见；时间安排与背景技能判定没有显示。
  - 来源：[Community walkthrough — GameFAQs](https://gamefaqs.gamespot.com/pc/370633-pentiment/faqs/82597)
  - 图片出处：[游戏商店/官方页面](https://limitedrungames.com/products/switch-limited-run-229-pentiment)（原图：`https://images.loopyhop.com/gameplayatlas/35140f1879a28cefe39ed635.webp`）
- **博德之门3**（Baldur’s Gate 3）：当前说话者的职业和种族经常开放额外对话选项；选项的出现与之后是否还需检定是不同层次。
  - 观察要点：沿用已有资料中的系统参考图，帮助辨认作品；本条的对话或事件规则以文字来源为准。
  - 来源：[Community wiki — BG3 Wiki](https://bg3.wiki/wiki/Dialogue)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1086940/)（原图：`https://images.loopyhop.com/gameplayatlas/118fe18b49ba1f54e8ff9c47.jpg`）

**对比**

Pentiment 把学识与生活背景放进个人见闻；博德之门3还让队伍中由谁开口影响可用话题。

**组合建议**

组合提案：在安全据点重新分配有限的学习点，改变下次调查可用的专业话题；旧证据保留，但不能同时精通所有领域。

**相关机制**：换一个角色承接前面的后果（`narrative-perspective-handoff`，叙事）；在对方说完前介入（`narrative-conversation-intervention`，叙事）；把早先的选择留到后来结算（`narrative-delayed-choice-consequences`，叙事）；选择不回答，让对方继续（`narrative-deliberate-silence`，叙事）

**上手演练**

- 情境：医师背景的角色遇到一名声称只是疲劳的病人。
- 行动：玩家选择额外的“追问伤口变化”话题。
- 结果：病人提供新细节，但也开始防备玩家的调查。
- 下一步：玩家决定继续用专业身份追问，还是换个普通话题。

**小原型**

- 范围：small；交互：solo
- 第一步：做两个背景标签、三段共用对话和各一条专属话题。
- 常见坑：专属选项若总是无代价成功，角色身份会变成寻找最优攻略。
- 可观察的试玩问题：玩家能否从自身背景猜到会出现哪种话题，同时仍认真选择？

---

## 用做出的东西回应对方 · `narrative-service-as-response`

> 选择递出什么，也是在决定对话往哪走。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/narrative-service-as-response/
- 标签：narrative, information, creativity

**规则**

角色通过需求和谈话提供线索，玩家用制作并递交的物品表达回应。系统读取实际交付结果，改变角色反应或后续故事；重点不只是订单是否合格，而是操作结果承担了对白选择的作用。

**核心循环**

1. 听取需求与心情线索
2. 选择要制作的东西
3. 交付并观察角色反应
4. 把新信息用于下一次服务

**设计取舍**

- 严格照做，还是根据对方的处境做一点调整？
- 想得到某个回应时，是否值得牺牲眼前的满意度？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 物品与回应的关系 | 线索明确，玩家才会觉得自己通过行动表达，而非碰巧触发分支。 |
| 影响故事的交付节点 | 少量重要节点能控制写作量；若每次配方都改剧情，分支会迅速增长。 |

**代表案例**

- **VA-11 HALL-A：赛博朋克酒保行动**（VA-11 Hall-A: Cyberpunk Bartender Action）：玩家通过调制和提供饮品影响分支故事，主要选择体现在服务操作中，而非传统对白菜单。
  - 观察要点：沿用已有资料中的系统参考图，帮助辨认作品；本条的对话或事件规则以文字来源为准。
  - 来源：[Official store — Sukeban Games](https://store.steampowered.com/app/447530/VA11_HallA_Cyberpunk_Bartender_Action/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/447530/)（原图：`https://images.loopyhop.com/gameplayatlas/a8363bca81ffeb74beb50014.jpg`）
- **咖啡心语**（Coffee Talk）：顾客的故事分支与玩家如何服务他们有关；倾听需求并选择饮品，是参与对话发展的方式。
  - 观察要点：系统参考图：顾客对话与饮品配料、口味及冲泡界面并列展示。
  - 来源：[Official store — Toge Productions](https://store.steampowered.com/app/914800/)
  - 图片出处：[游戏商店/官方页面](https://www.inverse.com/gaming/coffee-talk-xbox-game-pass)（原图：`https://images.loopyhop.com/gameplayatlas/3536338a861d3501c5708f85.avif`）

**对比**

VA-11 Hall-A 用调酒把服务与人物状态连接；Coffee Talk 用咖啡馆的饮品选择承接顾客故事。两者都不意味着每杯饮品必然改变结局。

**组合建议**

组合提案：常用原料缺货时，玩家选择替代品；保持味道可能让顾客安心，说明替换原因则可能开启关于供货问题的新话题。

**相关机制**：用身份和经历打开额外话题（`narrative-background-dialogue-access`，叙事）；在对方说完前介入（`narrative-conversation-intervention`，叙事）；选择不回答，让对方继续（`narrative-deliberate-silence`，叙事）；拿证据反驳某一句话（`narrative-evidence-rebuttal`，叙事）

**上手演练**

- 情境：常客说想清醒一点，却习惯性点了很浓的甜饮。
- 行动：玩家根据前面的谈话递出一杯更清爽的替代饮品。
- 结果：常客询问原因，谈话转向今晚要完成的工作。
- 下一步：下次服务时，玩家已经知道他的具体压力来源。

**小原型**

- 范围：small；交互：solo
- 第一步：做两名顾客、三种成品和一个因交付不同而变化的后续对话。
- 常见坑：若看不出物品如何影响人物，玩家只能逐个试配方。
- 可观察的试玩问题：玩家能否解释自己为何做这件东西，并从回应看出表达是否被接收？

---

## 换一个角色承接前面的后果 · `narrative-perspective-handoff`

> 换了视角，也要接住上一个角色留下的局面。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/narrative-perspective-handoff/
- 标签：narrative, information, planning

**规则**

一条故事由多个可操控角色共同推进，角色拥有不同目标和信息。玩家先以某个角色作出选择，再在另一视角中遇到它造成的局面；切换可以由章节安排，也可以让玩家在允许的节点主动跳转。

**核心循环**

1. 以当前角色处理眼前目标
2. 留下会影响别人的结果
3. 切到另一角色面对结果
4. 重新选择并影响后续视角

**设计取舍**

- 为了当前角色方便，是否愿意给另一角色制造麻烦？
- 玩家知道的事实，是否该让尚不知情的角色据此行动？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 切换控制权 | 固定切换便于安排节奏；自由跳转增加查找因果的空间，也需要清晰的时间标记。 |
| 跨视角影响的数量 | 先让一个行动改变另一场景，比让所有人物互相牵连更容易理解和制作。 |

**代表案例**

- **428：被封锁的涩谷**（428: Shibuya Scramble）：多个角色的故事并行展开，一个角色的选择可能让另一人的路线陷入困境，玩家需要跨视角调整事件。
  - 观察要点：系统参考图：时间表并列展示角色路线与分支结果。
  - 来源：[Official publisher — Spike Chunsoft](https://www.spike-chunsoft.com/games/428-shibuya-scramble/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/648580/)（原图：`https://images.loopyhop.com/gameplayatlas/bcc3ea580f3bf91c4db5a69c.jpg`）
- **底特律：化身为人**（Detroit: Become Human）：玩家先后扮演 Kara、Connor 和 Markus，个人行动影响各自命运及共同世界；视角主要由章节推进安排。
  - 观察要点：系统参考图：角色正在屋顶场景中移动；这张图没有展示视角交接界面。
  - 来源：[Official developer — Quantic Dream](https://www.quanticdream.com/en/detroit-become-human)
  - 图片出处：[游戏商店/官方页面](https://www.games.ch/detroit-become-human/test/review-huai/seite-4.html)（原图：`https://images.loopyhop.com/gameplayatlas/44b1b24b7e0bc5243a0534c0.jpg`）

**对比**

428 允许围绕相互影响的路线反复调整；底特律更多用章节切换让玩家承接不同人物的处境。

**组合建议**

组合提案：两位玩家各控制一个视角，只能看到自己的场景；通过描述对方留下的痕迹，协商下一次行动。

**相关机制**：用身份和经历打开额外话题（`narrative-background-dialogue-access`，叙事）；在对方说完前介入（`narrative-conversation-intervention`，叙事）；把早先的选择留到后来结算（`narrative-delayed-choice-consequences`，叙事）；选择不回答，让对方继续（`narrative-deliberate-silence`，叙事）

**上手演练**

- 情境：角色甲为了躲雨，把巷口的栅门关上。
- 行动：视角切到运货的乙，玩家发现原路线被堵住。
- 结果：乙可以绕路耽误交付，或找甲借钥匙。
- 下一步：乙的选择会决定甲下一幕是否需要离开藏身处。

**小原型**

- 范围：medium；交互：solo
- 第一步：做两位角色、同一地点的两个视角和一个共享门锁状态。
- 常见坑：要区分角色知道什么与玩家知道什么，并让时间顺序可以追踪。
- 可观察的试玩问题：切换后玩家能否指出当前障碍来自自己先前的哪个行动？

---

## 重过同一段时间，换一种事件顺序 · `narrative-loop-event-schedule`

> 世界回到起点，玩家用上一轮的发现改变下一轮安排。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/narrative-loop-event-schedule/
- 标签：time, information, discovery

**规则**

一段时间内的事件按规则推进，到终点或失败后世界状态重置，玩家保留已经理解的信息。下一轮可以更早赶到地点、先处理前置条件或尝试新对话，观察事件链如何改变。重点是重新安排整段事件，不是逐帧撤销刚才的动作。

**核心循环**

1. 观察这一轮的事件顺序
2. 记住障碍与时间条件
3. 重置后改变行动安排
4. 验证变化并获得下一条线索

**设计取舍**

- 本轮继续追一个新发现，还是先验证已经想到的解法？
- 提早改变一个事件，是否会错过原本想观察的后续？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 循环长度 | 短循环便于试验；长循环需要跳过已知流程的办法，减少重复劳动。 |
| 跨循环保留的内容 | 只保留知识会强调理解；保留部分物品或关系会改变解题方式，需要明确说明。 |

**代表案例**

- **十二分钟**（Twelve Minutes）：角色回到进入公寓的起点，玩家利用已知的来访与对话信息，改变下一轮的行动来尝试突破循环。
  - 观察要点：系统参考图：俯视公寓中的角色与房间分布可见；单张图没有展示循环重置。
  - 来源：[Official store — Luis Antonio / Annapurna](https://store.steampowered.com/app/1097200/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1097200/)（原图：`https://images.loopyhop.com/gameplayatlas/d6dbf07688489a436c188148.jpg`）
- **星际拓荒**（Outer Wilds）：太阳系在时间循环中变化，地点会随时间出现不同状态；玩家利用观察到的时机，在下一轮选择不同目的地和到达顺序。
  - 观察要点：沿用已有资料中的系统参考图，帮助辨认作品；本条的对话或事件规则以文字来源为准。
  - 来源：[Developer article — PlayStation Blog](https://blog.playstation.com/archive/2019/10/08/explore-a-solar-system-that-resets-every-22-minutes-in-the-outer-wilds-out-this-month)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/753640/)（原图：`https://images.loopyhop.com/gameplayatlas/af8c5df33c6da23985a57e16.jpg`）

**对比**

十二分钟把循环压缩在公寓中的人物事件；Outer Wilds 把时间条件铺到整个太阳系。两者都不依赖把角色数值永久练高。

**组合建议**

组合提案：一个短循环里有三份限时送货任务，重置后库存恢复，但玩家保留已发现的捷径和顾客作息，逐轮调整交付顺序。

**相关机制**：拿证据反驳某一句话（`narrative-evidence-rebuttal`，叙事）；把有限时段分给不同线索（`narrative-investigation-time-slots`，叙事）；用身份和经历打开额外话题（`narrative-background-dialogue-access`，叙事）；在对方说完前介入（`narrative-conversation-intervention`，叙事）

**上手演练**

- 情境：第一轮玩家看到信使在第三分钟经过锁着的大门。
- 行动：重置后，玩家先到门房借钥匙，再去大门等候。
- 结果：信使这次按时通过，带来之前没出现的后续事件。
- 下一步：玩家据此调整下一轮去见收信人的时间。

**小原型**

- 范围：medium；交互：solo
- 第一步：做一张小地图、三个定时事件和一个循环重置按钮，知识记在简单笔记里。
- 常见坑：若关键状态没有正确重置，因果规则会变得无法信任；长段重复对白也要能跳过。
- 可观察的试玩问题：每次重来时，玩家是否带着新假设，而非重复同一套操作？

---

## 在对方说完前介入 · `narrative-conversation-intervention`

> 何时开口或行动，也能改变正在发生的对话。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/narrative-conversation-intervention/
- 标签：timing, narrative, information

**规则**

对方说话或事件演出期间出现短暂的介入机会。玩家可以立即插话或行动，改变正在进行的场景；也可以放过机会，听完或让原进程继续。它关注是否打断当前行为，而非只是轮到自己时选一句回答。

**核心循环**

1. 观察正在发生的言行
2. 识别可介入的机会
3. 打断或让过程继续
4. 处理改变后的对话局面

**设计取舍**

- 现在制止能避免风险，但是否会漏听重要信息？
- 用行动表达立场，还是让对方把话说完再决定？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 介入提示的预告量 | 有足够预告才能让玩家做判断；突然闪一下更像反应测试。 |
| 放弃介入的后续 | 不介入也应产生可理解的剧情，而不总是直接失败。 |

**代表案例**

- **质量效应2（2010版）**（Mass Effect 2 (2010 Edition)）：部分对话中出现楷模或叛逆介入机会，玩家可在提示时触发行动，改变当前场景的走向。
  - 观察要点：系统参考图：对话场景中可见人物特写；打断提示没有显示。
  - 来源：[Official EA game manual](https://eaassets-a.akamaihd.net/eahelp/manuals/mass-effect-2-manuals_PC_en_GB.pdf)
  - 图片出处：[游戏商店/官方页面](https://www.ea.com/games/mass-effect/mass-effect-2)（原图：`https://images.loopyhop.com/gameplayatlas/ecc775c00da27cdf5a2df610.avif`）
- **狼奔豕突**（Oxenfree）：回应气泡可以在别人仍说话时出现，玩家可提前开口打断，也可等待或不介入；角色会承接这样的谈话节奏。
  - 观察要点：系统参考图：角色上方同时出现多个对话气泡选项。
  - 来源：[Reported gameplay observation — TIME review](https://time.com/4178013/review-oxenfree-wrestles-with-teenage-distress-and-devastation/)
  - 图片出处：[游戏商店/官方页面](https://www.androidcentral.com/tune-your-radio-terror-oxenfree-android)（原图：`https://images.loopyhop.com/gameplayatlas/caa9cb5cddafe31694f11cb7.jpg`）

**对比**

质量效应2的介入常表现为明确的行动提示；Oxenfree 把介入融入连续的口语交流。

**组合建议**

组合提案：谈判中提前显示对方即将采取的行动，让玩家决定打断劝阻，还是等他说完以获取更多动机。

**相关机制**：用身份和经历打开额外话题（`narrative-background-dialogue-access`，叙事）；选择不回答，让对方继续（`narrative-deliberate-silence`，叙事）；拿证据反驳某一句话（`narrative-evidence-rebuttal`，叙事）；换一个角色承接前面的后果（`narrative-perspective-handoff`，叙事）

**上手演练**

- 情境：守卫边说话边伸手去拉警铃，出现介入提示。
- 行动：玩家立即打断，出示通行证。
- 结果：拉铃动作停止，但守卫没说完关于失踪货物的线索。
- 下一步：玩家需要在后续对话中另找机会补问。

**小原型**

- 范围：small；交互：solo
- 第一步：写一段可中断的台词和两条后续；先用字幕和按钮验证，不制作复杂演出。
- 常见坑：必须处理被打断台词、字幕和动作的状态，不让角色同时说两句话。
- 可观察的试玩问题：玩家能否清楚说明自己选择了介入时机，而非误以为必须抢按？

---
