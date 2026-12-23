# 关系（relationships）

> 角色关系、礼物、联姻与好感。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 送礼偏好与分配 · `relationships-gift-allocation`

> 把有限礼物送给合适的人，换取关系或实用回馈。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/relationships-gift-allocation/
- 标签：planning, progression, information

**规则**

玩家从礼物库存中选择对象和物品。接收者的偏好、赠送次数限制或剧情门槛改变收益；台词、关系记录或回礼让玩家修正下一次分配。

**核心循环**

1. 了解对象
2. 获得礼物
3. 分配并赠送
4. 记录反应

**设计取舍**

- 稀有礼物给最喜欢的角色，还是给能立即提供能力的人？
- 未知偏好值得试错，还是重复已知的安全选择？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 偏好差异 | 差异越大，记住人物细节越有价值。 |
| 赠送上限 | 上限越低，单次分配越重要，也越容易形成等待。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：村民有喜爱和厌恶的礼物，一般每周可送两份；生日会显著放大送礼效果。
  - 观察要点：系统参考图：人物对话和私人空间让礼物对象具有人格；这里没有展示赠礼操作。
  - 来源：[Official Stardew Valley Wiki](https://stardewvalleywiki.com/Friendship)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/579cfdf513157daca13b8c29.jpg`）
- **哈迪斯**（Hades）：多数可赠礼角色初次收到蜜露会给纪念品；同一种礼物跨人物使用，重点转为先解锁谁的回礼。
  - 观察要点：系统参考图：观察冥界之家的角色对话；蜜露与纪念品的交换不在这张图中。
  - 来源：[Community wiki](https://hades.fandom.com/wiki/Nectar)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1145360/)（原图：`https://images.loopyhop.com/gameplayatlas/169a5866d8cd3a448cb61ece.jpg`）

**对比**

星露谷强调物品与人物的匹配；哈迪斯更强调同一资源在人物之间的分配。

**组合建议**

组合创意：采集物既能制作装备，也能赠给教练换取招式；每种关系投资都放弃一部分装备进度。

**相关机制**：联姻与家族连接（`relationships-dynastic-marriage`，关系）；敌人下一步提前公开（`combat-intent-preview`，战斗）；部位破坏改写战局（`combat-part-destruction`，战斗）；暂停战斗再分配指令（`combat-pause-orders`，战斗）

**上手演练**

- 情境：你只有一枚稀有果实，两位角色都值得维持关系，但偏好不同。
- 行动：你把果实送给已经确认喜欢它的人，把普通礼物留给另一位。
- 结果：对方的反应验证了偏好，关系进度增加，稀有礼物也消耗掉了。
- 下一步：根据反馈补充偏好记录，安排下一批礼物给谁。

**小原型**

- 范围：small；交互：solo
- 第一步：做三位角色、六种礼物和可记录的喜欢、普通、讨厌三种反应。
- 常见坑：不必先写大量台词；先让偏好能被观察与记忆，避免纯试错查表。
- 可观察的试玩问题：礼物不足时，观察玩家是否依据偏好和目标分配，而非每人机械送一份。

---

## 日常交流节奏 · `relationships-daily-contact`

> 用每日有限的交流收益，让“顺路看看朋友”成为路线选择。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/relationships-daily-contact/
- 标签：time, planning, narrative

**规则**

玩家找到角色并交谈；同一天重复互动通常不会反复刷同样的收益。新台词和关系变化提供反馈，行程时间则是隐形成本。

**核心循环**

1. 查看今日行程
2. 找到角色
3. 完成一次交流
4. 安排下一站

**设计取舍**

- 为了一个人绕远路，还是兼顾几位顺路的朋友？
- 把时间留给挣钱，还是维持熟悉的人际关系？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 每日收益次数 | 限一次可抑制刷对话，但需要足够丰富的日常内容。 |
| 角色可达性 | 分散的日程增加路线规划，固定集合点更轻松。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：每日交谈可增加友谊；部分关系在没有交流的日子会衰减，达到特定关系阶段后规则会变化。
  - 观察要点：系统参考图：村民聚集和对话入口降低找人成本；节日画面不代表普通日聊天奖励。
  - 来源：[Official Stardew Valley Wiki](https://stardewvalleywiki.com/Friendship)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/c73b8ea0158057e06df20b5d.jpg`）
- **波西亚时光**（My Time at Portia）：与角色每天首次聊天增加关系，继续重复同一次聊天没有同样收益；还可搭配送礼等社交动作。
  - 观察要点：系统参考图：公共活动把许多居民放到同一空间；每日首次聊天的收益需查文字规则。
  - 来源：[Community wiki](https://mytimeatportia.fandom.com/wiki/Social_interactions)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/666140/)（原图：`https://images.loopyhop.com/gameplayatlas/e025d5c2d542fa3ad19c26ca.jpg`）

**对比**

星露谷的维系还涉及衰减例外；波西亚让聊天成为多种日常社交动作中的低成本选项。

**组合建议**

组合创意：经营送货路线时可顺路拜访老顾客；只在真实完成一次交流后获得关系，不把经过门口当成打卡。

**相关机制**：共同活动安排（`relationships-date-itinerary`，关系）；关系阶段解锁事件（`relationships-bond-scenes`，关系）；联姻与家族连接（`relationships-dynastic-marriage`，关系）；限时委托交付（`commerce-timed-contracts`，商业与贸易）

**上手演练**

- 情境：今天只剩一段空闲时间，一位朋友顺路，另一位在较远的码头。
- 行动：你选择先拜访码头那位，放弃今天多采一次材料。
- 结果：获得一次交流与新的台词，但当天的生产时间减少了。
- 下一步：明天根据人物行程重新安排拜访顺序。

**小原型**

- 范围：small；交互：solo
- 第一步：做三个有固定行程的角色、一天三个时段与每人每日一次有效交流。
- 常见坑：如果只是每天点同一句话，关系会变签到；先加入可见的日程或对话变化。
- 可观察的试玩问题：观察玩家是否调整自己的路线照顾关系，而非交流收益只靠反复点击。

---

## 关系阶段解锁事件 · `relationships-bond-scenes`

> 通过持续互动解锁人物片段，让数值进度变成可感知的关系变化。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/relationships-bond-scenes/
- 标签：narrative, progression, time

**规则**

玩家投入互动时间积累关系；达到门槛后，还要满足人物在场、日期或地点条件。完成事件得到新的认识或能力，下一阶段提供新的目标。

**核心循环**

1. 选择想了解的人
2. 积累关系
3. 满足事件条件
4. 经历事件与新目标

**设计取舍**

- 优先看完一个人的故事，还是浅度了解更多人？
- 门槛满足后主动找事件，还是等日常自然相遇？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 阶段间距 | 间距越大，单次事件要承担更强的回报感。 |
| 触发条件透明度 | 隐藏条件增加发现感，也可能让已投入的玩家卡住。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：心事件常按友谊心数与地点、时间等条件触发；提升友谊并不等于立即播放全部事件。
  - 观察要点：系统参考图：人物专属室内对话；不能仅凭截图判断这是哪一级心事件。
  - 来源：[Official Stardew Valley Wiki](https://stardewvalleywiki.com/Friendship)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/579cfdf513157daca13b8c29.jpg`）
- **女神异闻录4 黄金版**（Persona 4 Golden）：可主动推进的社群通过相处与剧情提升等级；不同人物有开放日期、能力或其他社群前置条件。
  - 观察要点：系统参考图：人物立绘、台词和日历同屏；不能仅凭对话画面确定社群等级。
  - 来源：[Community wiki](https://megamitensei.fandom.com/wiki/Social_Link/Ai_Ebihara)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1113000/)（原图：`https://images.loopyhop.com/gameplayatlas/36bcffc9e77c6d2af61ba4e0.jpg`）

**对比**

星露谷把事件埋在日常空间里；P4G把社群推进放入有限的日历安排。

**组合建议**

组合创意：探险伙伴的关系事件不是额外奖励房，而是揭示一条新路线；理解人物后，旧地图也产生新的用途。

**相关机制**：日常交流节奏（`relationships-daily-contact`，关系）；共同活动安排（`relationships-date-itinerary`，关系）；联姻与家族连接（`relationships-dynastic-marriage`，关系）；关系身份转换（`relationships-relationship-commitment`，关系）

**上手演练**

- 情境：一位角色的关系达到门槛，提示他傍晚会在车站出现。
- 行动：你把其他活动提前，傍晚前往车站找他。
- 结果：触发一段新事件，角色透露此前不知道的事情，下一阶段目标出现。
- 下一步：带着新的理解选择接下来怎样互动。

**小原型**

- 范围：small；交互：solo
- 第一步：做一位角色、两个关系阶段和一个明确的时间地点触发条件。
- 常见坑：事件条件太隐蔽会让进度看似卡住；先提供能理解的线索。
- 可观察的试玩问题：达到门槛后，玩家能否不查攻略找到事件，并记住事件带来的新信息。

---

## 同伴立场反馈 · `relationships-companion-approval`

> 让队友对玩家的选择表达不同判断，形成队伍内部的取舍。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/relationships-companion-approval/
- 标签：narrative, risk, cooperation

**规则**

玩家在任务和对话中表态；相关同伴按自己的价值观增加或降低认可。反应会影响后续交流与关系，但不是一根全世界通用的善恶条。

**核心循环**

1. 遇到价值冲突
2. 考虑同伴立场
3. 作出选择
4. 接收个人反应

**设计取舍**

- 坚持自己的角色，还是为了喜欢的同伴改变决定？
- 带谁参与这次任务，会改变哪些关系风险？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 反馈可见程度 | 立即显示增减便于学习，也容易变成迎合数值。 |
| 离队阈值 | 严厉阈值让分歧有重量，也提高试错成本。 |

**代表案例**

- **博德之门3**（Baldur’s Gate 3）：同伴有各自的认可度，许多对话和行动触发不同人物的赞同或反对。
  - 观察要点：系统参考图：营地中的同伴近景；这张图不显示赞同提示或认可数值。
  - 来源：[Community wiki](https://bg3.wiki/wiki/Approval)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1086940/)（原图：`https://images.loopyhop.com/gameplayatlas/cb3361baf16bca4e0b8f4f24.jpg`）
- **龙腾世纪：起源**（Dragon Age: Origins）：队友按任务决定与对话改变认可，礼物也可影响关系；认可还关联部分人物奖励和互动。
  - 观察要点：系统参考图：一起作战的队友是关系系统的对象；战斗画面不证明认可变化。
  - 来源：[Community wiki](https://dragonage.fandom.com/wiki/Approval_(Origins))
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/47810/)（原图：`https://images.loopyhop.com/gameplayatlas/d82c80e86f84d35cfff1da0d.jpg`）

**对比**

两者都让人物价值观成为规则；起源的礼物系统提供额外的关系修复渠道。

**组合建议**

组合创意：战术撤退可保住队伍，却让崇尚荣誉的伙伴不满；让战斗目标与人物目标偶尔冲突。

**相关机制**：阵营声望记账（`relationships-faction-reputation`，关系）；对话说服检定（`relationships-persuasion-checks`，关系）；关系身份转换（`relationships-relationship-commitment`，关系）；秘密与要挟筹码（`relationships-secrets-leverage`，关系）

**上手演练**

- 情境：队友甲重视守约，队友乙更在意报酬，雇主提出临时加价换目标。
- 行动：你决定守住原承诺，并说明自己的理由。
- 结果：甲表示认可，乙抱怨损失，两段关系出现不同变化。
- 下一步：继续任务前考虑谁同行，以及是否需要和不满的队友谈谈。

**小原型**

- 范围：small；交互：solo
- 第一步：做两名立场不同的同伴、三个有冲突的选择和各自独立的反馈记录。
- 常见坑：避免把所有选择都写成明显善恶题；立场差异应让两方都有可理解的理由。
- 可观察的试玩问题：让玩家预测两人的反应，观察他们能否理解立场却仍作出自己的选择。

---

## 对话说服检定 · `relationships-persuasion-checks`

> 把说服变成可准备、会失败、能改变后续路径的行动。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/relationships-persuasion-checks/
- 标签：information, risk, narrative

**规则**

玩家选择劝说、威胁或其他论证方式；技能、已知线索及随机结果决定能否过关。成功改变对方行为，失败要面对新的局面或另找办法。

**核心循环**

1. 理解对方诉求
2. 收集优势条件
3. 选择论证并检定
4. 承担结果

**设计取舍**

- 现在冒险说服，还是先找证据再来？
- 选择胜率最高的话，还是符合角色立场的话？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 重试规则 | 可重试鼓励准备；一次性机会强化不可逆选择。 |
| 失败后内容 | 失败开出不同路径，比只阻挡进度更鼓励尝试。 |

**代表案例**

- **博德之门3**（Baldur’s Gate 3）：说服属于魅力技能，许多对话选项需要能力检定；技能和可用加值影响通过机会。
  - 观察要点：系统参考图：角色对话镜头；图中未显示骰子、难度或成功概率。
  - 来源：[Community wiki](https://bg3.wiki/wiki/Persuasion)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1086940/)（原图：`https://images.loopyhop.com/gameplayatlas/f25801bbf160e88df683e567.jpg`）
- **极乐迪斯科**（Disco Elysium）：主动检定分红色与白色；白色检定满足条件可再试，红色检定通常只有一次机会。
  - 观察要点：系统参考图：技能界面展示不同能力的投入；它不是一张正在执行对话检定的画面。
  - 来源：[Community wiki](https://discoelysium.fandom.com/wiki/Skills)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/632470/)（原图：`https://images.loopyhop.com/gameplayatlas/bf7db5548173f5ddca2fdc12.jpg`）

**对比**

BG3强调角色构筑与加值；极乐迪斯科用重试类别显著改变“现在要不要试”的判断。

**组合建议**

组合创意：先观察现场可找到谈判筹码，线索既用于逻辑解谜，也改变说服条件；不要求玩家只刷口才。

**相关机制**：秘密与要挟筹码（`relationships-secrets-leverage`，关系）；同伴立场反馈（`relationships-companion-approval`，关系）；阵营声望记账（`relationships-faction-reputation`，关系）；关系身份转换（`relationships-relationship-commitment`，关系）

**上手演练**

- 情境：守门人拒绝通行，你可以立即劝说，也能先找能证明身份的信件。
- 行动：你先取得信件，再选择与证据相符的说法。
- 结果：准备改变了说服条件；成功能通行，失败则要另找入口。
- 下一步：根据结果推进目标，或寻找新的证据与替代办法。

**小原型**

- 范围：small；交互：solo
- 第一步：做一场对话、一条可搜集证据和一个失败后仍可走的替代路线。
- 常见坑：先说明哪些准备有帮助；只有不透明骰点会让玩家难以理解失败。
- 可观察的试玩问题：观察玩家是否为了提高说服把握主动搜集证据，并在失败后继续行动。

---

## 共同活动安排 · `relationships-date-itinerary`

> 把约会或聚会设计成有限时间内的一组活动选择。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/relationships-date-itinerary/
- 标签：planning, time, narrative

**规则**

玩家邀请可互动的角色，选择地点和活动。偏好、可用时间与活动预算限制安排；即时反应与结算关系让玩家判断这次相处是否合拍。

**核心循环**

1. 邀请并约定时间
2. 选择活动组合
3. 执行并观察反应
4. 结算本次相处

**设计取舍**

- 选对方喜欢的安全项目，还是尝试新活动？
- 把预算集中到一项活动，还是安排多种小体验？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 活动预算 | 预算紧促使取舍，预算宽更像自由闲逛。 |
| 偏好线索 | 明确线索奖励观察；完全隐藏容易变成查表。 |

**代表案例**

- **波西亚时光**（My Time at Portia）：玩耍和约会包含吃饭、聊天及小游戏等活动，活动消耗行动点并影响当次心情。
  - 观察要点：系统参考图：两名角色在餐桌前共同用餐；观察共同活动的空间，行动点结算未显示。
  - 来源：[Community wiki](https://mytimeatportia.fandom.com/wiki/Play_and_Date)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/666140/)（原图：`https://images.loopyhop.com/gameplayatlas/5d64bd3348205ed146609b39.jpg`）
- **星露谷物语**（Stardew Valley）：玩家可以邀请符合条件的村民看电影，并为其选择零食；人物对影片和零食有不同偏好。
  - 观察要点：系统参考图：节日中的人物互动，供社交呈现参考；这不是电影院或约会过程截图。
  - 来源：[Official Stardew Valley Wiki](https://stardewvalleywiki.com/Movie_Theater)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/c73b8ea0158057e06df20b5d.jpg`）

**对比**

波西亚突出多项活动中的行动点分配；星露谷电影院把相处简化为影片、零食与人物偏好的匹配。

**组合建议**

组合创意：约朋友野餐需要先选择路线，再用沿途采集物做料理；活动好坏由准备和路线共同决定。

**相关机制**：日常交流节奏（`relationships-daily-contact`，关系）；关系阶段解锁事件（`relationships-bond-scenes`，关系）；联姻与家族连接（`relationships-dynastic-marriage`，关系）；加工保鲜（`cooking-food-preservation`，烹饪）

**上手演练**

- 情境：约会还剩两个时段，对方喜欢安静，你预算只能选两个普通活动或一个昂贵活动。
- 行动：你先安排公园散步，再根据反馈决定要不要去热闹餐厅。
- 结果：活动反馈透露偏好，时间和预算同步减少。
- 下一步：调整剩余安排，结束后记录下次值得保留的活动。

**小原型**

- 范围：small；交互：solo
- 第一步：做一位角色、四种活动、有限时段与预算，以及每项活动后的明确反应。
- 常见坑：先不要给每个地点做完整小游戏；先验证安排顺序和偏好信息是否形成选择。
- 可观察的试玩问题：在第一次反馈后，观察玩家是否修改原计划，并能解释原因。

---

## 阵营声望记账 · `relationships-faction-reputation`

> 把各方对玩家的评价分开记录，让同一行动产生不同后果。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/relationships-faction-reputation/
- 标签：narrative, economy, risk

**规则**

玩家完成任务、帮助或伤害某个群体；各方独立记录态度。称号、敌对、对话或特殊能力反馈关系变化，玩家据此选择继续站队或维持灰色空间。

**核心循环**

1. 识别利益相关方
2. 选择帮助对象
3. 更新多方评价
4. 利用或承受新待遇

**设计取舍**

- 拿眼前奖励是否会封掉另一方的长期机会？
- 同时积累敬畏和信任，比单纯讨好更适合角色吗？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 评价维度 | 双维度可保留矛盾评价，单轴更易读。 |
| 跨阵营影响 | 连带影响越强，站队越有战略重量。 |

**代表案例**

- **辐射：新维加斯**（Fallout: New Vegas）：不同阵营分别记录声望；正面名望与负面恶名可共同形成混合评价，敌意可能导致攻击。
  - 观察要点：系统参考图：可进入的聚落空间；声望如何改变待遇并没有在静态风景中显示。
  - 来源：[Community wiki](https://fallout.fandom.com/wiki/Fallout%3A_New_Vegas_reputations)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/22380/)（原图：`https://images.loopyhop.com/gameplayatlas/42e8a0d74808bbf1b7345009.jpg`）
- **暴君**（Tyranny）：阵营关系以好感与愤怒两条尺度记录，关系进展还可解锁对应能力。
  - 观察要点：系统参考图：队伍与城镇人物处于同一场景；好感、愤怒两条评价未显示。
  - 来源：[Community wiki](https://tyranny.fandom.com/wiki/Reputation)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/362960/)（原图：`https://images.loopyhop.com/gameplayatlas/c192d2a6a9fb834eddab2afe.jpg`）

**对比**

新维加斯强调世界如何接纳或敌视玩家；暴君进一步把关系方向接到能力奖励上。

**组合建议**

组合创意：同一批货卖给军方会抬高商会戒心；声望改变市场渠道，迫使玩家选择长期客户。

**相关机制**：同伴立场反馈（`relationships-companion-approval`，关系）；对话说服检定（`relationships-persuasion-checks`，关系）；关系身份转换（`relationships-relationship-commitment`，关系）；秘密与要挟筹码（`relationships-secrets-leverage`，关系）

**上手演练**

- 情境：商会与走私者都想要同一批货，帮助一方会影响另一方的态度。
- 行动：你把货交给商会，获得报酬，同时放弃走私者给的路线情报。
- 结果：两方各自记录你的行为，后续报价或通行机会发生变化。
- 下一步：面对下一项任务，结合当前关系决定继续站队还是修复另一方。

**小原型**

- 范围：small；交互：solo
- 第一步：做两个阵营、三次有连带影响的任务和两个由关系改变的后续选项。
- 常见坑：先确保后果可追溯；太多阵营与隐藏数值会让关系变化难以归因。
- 可观察的试玩问题：观察玩家是否把未来通行或交易机会纳入当前任务选择。

---

## 秘密与要挟筹码 · `relationships-secrets-leverage`

> 把搜集来的秘密变成公开、交换或保留的社会资源。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/relationships-secrets-leverage/
- 标签：information, risk, narrative

**规则**

玩家通过观察或调查得知秘密，决定是否公开或向当事人索取回报。目标可能接受或拒绝；一旦信息公开，原本的独占筹码就可能消失。

**核心循环**

1. 发现秘密
2. 判断价值与风险
3. 提出条件或公开
4. 兑现并处理后果

**设计取舍**

- 立即换取利益，还是保留更有价值的未来筹码？
- 公开惩罚对方，会不会同时失去自己的谈判优势？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 秘密保鲜期 | 容易过期的信息要求及时行动，永久有效则鼓励囤积。 |
| 拒绝后果 | 自动曝光让威胁可信，也减少反悔空间。 |

**代表案例**

- **十字军之王3**（Crusader Kings III）：发现秘密后可尝试勒索取得牵制，用于施压人物互动；秘密的性质影响可获得的牵制。
  - 观察要点：系统参考图：人物档案与政治地图并置；牵制与勒索条件需另查规则。
  - 来源：[GameWatcher guide](https://www.gamewatcher.com/crusader-kings-3-schemes-secrets-hooks-intrigue)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1158310/)（原图：`https://images.loopyhop.com/gameplayatlas/f53f5b0423a2ff8949c8d002.jpg`）
- **旁观者**（Beholder）：房东监视租客并搜集违禁信息，可以举报，也可以用秘密勒索金钱或选择隐瞒。
  - 观察要点：观察人物档案、违禁信息和勒索信入口如何并列；图中不是已经成功收款的证明。
  - 来源：[Developer / store](https://store.steampowered.com/app/475550/Beholder/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/475550/)（原图：`https://images.loopyhop.com/gameplayatlas/6a0ddfe72a1051dcf74a08ec.jpg`）

**对比**

CK3把秘密变成可用于多种政治互动的筹码；旁观者把取舍紧贴家庭开支和租客命运。

**组合建议**

组合创意：侦探商店出售情报时，可选匿名摘要或实名证据；前者收益低但保留后续调查机会。

**相关机制**：对话说服检定（`relationships-persuasion-checks`，关系）；同伴立场反馈（`relationships-companion-approval`，关系）；阵营声望记账（`relationships-faction-reputation`，关系）；关系身份转换（`relationships-relationship-commitment`，关系）

**上手演练**

- 情境：你发现负责人隐瞒了一份账单，而你正需要进入他的仓库。
- 行动：你先私下提出交换：保守秘密，换取一次进入许可。
- 结果：对方可能接受或拒绝；公开秘密后，这份独占筹码就失去作用。
- 下一步：根据回应选择保留、兑现或公开，继续追求自己的目标。

**小原型**

- 范围：small；交互：solo
- 第一步：做一条可调查的秘密、一个有需求的目标和保留、交换、公开三个动作。
- 常见坑：先写清知情人和秘密是否已公开；状态不一致会直接破坏谈判可信度。
- 可观察的试玩问题：观察玩家是否会为了未来机会暂不兑现秘密，并理解公开的不可逆代价。

---

## 联姻与家族连接 · `relationships-dynastic-marriage`

> 用人物关系连接政治资源，把短期盟友和长期继承放在一起权衡。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/relationships-dynastic-marriage/
- 标签：planning, narrative, progression

**规则**

玩家比较可婚配人物及双方接受条件，安排婚姻。人物去向、家族联系或联盟随之变化；收益不能只看当前角色，还要考虑后续家族结构。

**核心循环**

1. 比较候选家族
2. 评估接受条件
3. 安排婚姻
4. 管理新关系

**设计取舍**

- 选强大的盟友，还是保住优秀人物在自己阵营？
- 眼前军事收益是否值得承担未来家族结构变化？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 人物转移规则 | 婚后转入哪一方，决定联姻是否伴随人才流失。 |
| 关系持续条件 | 随人物死亡而失效的关系需要持续维护。 |

**代表案例**

- **十字军之王3**（Crusader Kings III）：双方统治者的近亲之间结婚或订婚，可以建立联盟；是否能结盟取决于人物之间的亲缘距离。
  - 观察要点：系统参考图：人物、亲属与领地在同一管理界面；并未显示一个联姻提案。
  - 来源：[In-game encyclopedia transcription (CK3 Database)](https://ck3db.com/concepts/alliance)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1158310/)（原图：`https://images.loopyhop.com/gameplayatlas/f53f5b0423a2ff8949c8d002.jpg`）
- **全面战争：三国**（Total War: THREE KINGDOMS）：外交中的联姻可以送出或迎入家族人物；人物去向和外交关系是交易的重要组成。
  - 观察要点：系统参考图：两位领袖与外交菜单并列；联姻的接受条件不由这张地图证明。
  - 来源：[Developer / store](https://www.totalwar.com/news/diplomacy-in-total-war-three-kingdoms-part-1)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/779340/)（原图：`https://images.loopyhop.com/gameplayatlas/cb768e3a55a81773171482f5.jpg`）

**对比**

CK3将婚配嵌入代际继承；三国更直接地让婚姻成为人物流动与外交交易。

**组合建议**

组合创意：经营多个工匠家族的联盟，关系连接共享学徒名额；每次结盟要决定技艺传给谁。

**相关机制**：关系阶段解锁事件（`relationships-bond-scenes`，关系）；日常交流节奏（`relationships-daily-contact`，关系）；共同活动安排（`relationships-date-itinerary`，关系）；送礼偏好与分配（`relationships-gift-allocation`，关系）

**上手演练**

- 情境：家族有一位优秀继承人，两份婚约分别提供军事盟友与更有利的家族归属。
- 行动：你比较人物去向与后代归属，选择适合长期计划的一份婚约。
- 结果：家族关系网更新，眼前获得的盟友与未来保留的人才不完全相同。
- 下一步：下一代成长后，再根据新的家族结构安排合作关系。

**小原型**

- 范围：medium；交互：solo
- 第一步：用人物卡做两个家族、四位角色和明确的婚后归属规则。
- 常见坑：继承、亲属禁限和多代关系容易互相冲突；初版限制代数和可选关系。
- 可观察的试玩问题：确认婚约前，让玩家说明谁会离开、谁会继承，检查结果是否可预测。

---

## 关系身份转换 · `relationships-relationship-commitment`

> 让表白、交往与分手成为明确动作，而不只是好感数字增长。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/relationships-relationship-commitment/
- 标签：narrative, progression, risk

**规则**

玩家先积累关系，再通过特定互动提出身份改变。条件满足不必等于自动成功；明确的接受或拒绝改变可用互动，玩家需要为这次推进做准备。

**核心循环**

1. 建立关系基础
2. 准备承诺条件
3. 提出身份改变
4. 适应新的互动规则

**设计取舍**

- 继续维持熟悉的关系，还是冒拒绝风险更进一步？
- 需要稀缺物品的承诺，应该在什么时候完成？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 成功确定性 | 明确门槛降低挫败，概率接受增加犹豫与等待。 |
| 身份独占性 | 排他关系提高承诺重量，也会限制自由探索角色故事。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：达到关系门槛后赠送花束可开始交往；求婚还需要进一步条件和美人鱼吊坠。
  - 观察要点：系统参考图：与阿比盖尔的个人对话；截图没有展示花束、表白或求婚。
  - 来源：[Official Stardew Valley Wiki](https://stardewvalleywiki.com/Marriage)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/579cfdf513157daca13b8c29.jpg`）
- **波西亚时光**（My Time at Portia）：玩家使用同心结表白，对方可能拒绝；交往后开放约会等互动，分手也有对应物品。
  - 观察要点：系统参考图：共同用餐的人物关系场景；不能由画面确定双方已进入恋爱状态。
  - 来源：[Community wiki](https://mytimeatportia.fandom.com/wiki/Romance)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/666140/)（原图：`https://images.loopyhop.com/gameplayatlas/5d64bd3348205ed146609b39.jpg`）

**对比**

星露谷的关键物品像明确的阶段开关；波西亚在表白中保留接受的不确定性。

**组合建议**

组合创意：伙伴正式加入远征前，需要一起完成一顿纪念晚餐；把关系升级做成一次共同准备的行动。

**相关机制**：关系阶段解锁事件（`relationships-bond-scenes`，关系）；同伴立场反馈（`relationships-companion-approval`，关系）；联姻与家族连接（`relationships-dynastic-marriage`，关系）；阵营声望记账（`relationships-faction-reputation`，关系）

**上手演练**

- 情境：你与角色已经熟悉，但正式交往还需要准备一件特殊物品。
- 行动：你准备物品，在合适时机提出关系升级。
- 结果：接受或拒绝得到明确回应；成功后新的互动入口出现。
- 下一步：按新的关系身份继续相处，决定下一步投入多少时间。

**小原型**

- 范围：small；交互：solo
- 第一步：做两种关系身份、一个提议动作、一项前置条件与接受拒绝反馈。
- 常见坑：先确保身份变化真的改变互动；仅把数值换称呼难以体现承诺。
- 可观察的试玩问题：观察玩家是否清楚何时仍是普通关系，以及提出承诺会改变什么。

---
