# 商业与贸易（commerce）

> 价格、市场、契约、拍卖与自动贸易路线。

共 11 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 留住商品等下一轮再买 · `allocation-shop-reservation`

> 暂时买不起，也可以先保住这次机会。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/allocation-shop-reservation/
- 标签：planning, economy

**规则**

玩家标记商店中的某个物品，使它在刷新或下一轮补货时保留，未保留的格子继续更新。保留能等待资金或组合条件，却占掉发现新商品的位置；解除保留会重新开放这个位置。

**核心循环**

1. 找到暂时无法购买的目标
2. 标记保留并刷新其他格
3. 获得资金或改变需求
4. 购买目标或解除保留

**设计取舍**

- 为未来组合保留一件，会不会错过本轮更实用的新货？
- 资金够了，但需求已经变化，是否承认沉没成本并放弃？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 可保留格数 | 格数多降低错失焦虑，格数少让信息空间成为真实成本。 |
| 保留持续范围 | 只跨一次刷新适合轻决策，跨回合保留鼓励更长计划。 |

**代表案例**

- **背包乱斗**（Backpack Battles）：已公开的演示版规则允许保留商店物品，跨刷新或下一回合继续留在货架上，玩家可等待金币或背包空间。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Community wiki — documented demo rules](https://backpackbattles.wiki.gg/wiki/Game_Mechanics_%28demo%29)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/2427700/)（原图：`https://images.loopyhop.com/gameplayatlas/10835b1cf4b6192ac99951fc.jpg`）
- **超级自动宠物**（Super Auto Pets）：商店中的宠物和食物可以冻结，冻结的目标不会在刷新时被替换，适合等资金或等待已有宠物升级。
  - 观察要点：系统参考图：商店中可见队伍、金币与被冰冻保留的栏位。
  - 来源：[Community wiki — Super Auto Pets](https://superautopets.wiki.gg/wiki/The_Basics)
  - 图片出处：[游戏商店/官方页面](https://www.engadget.com/super-auto-pets-auto-battler-game-143026957.html)（原图：`https://images.loopyhop.com/gameplayatlas/ad7903f19c348aeeda28b844.jpg`）

**对比**

背包乱斗还要考虑物品能否装进背包；超级自动宠物主要考虑宠物队伍、升级与食物用途。

**组合建议**

组合提案：保留一件异形装备后，玩家在下一轮腾挪背包为它留空；若腾出的空间代价太高，可以取消预留改买小件。

**相关机制**：地区价差运输（`commerce-regional-arbitrage`，商业与贸易）；陈列与销售位置（`commerce-shop-display`，商业与贸易）；限时委托交付（`commerce-timed-contracts`，商业与贸易）；自动贸易路线（`commerce-trade-route-programming`，商业与贸易）

**上手演练**

- 情境：商店有一把六币大剑，你只有四币，下一轮能多拿三币。
- 行动：保留大剑，只刷新其他格子。
- 结果：大剑仍在，但少一个格子展示新物品。
- 下一步：下轮钱够了，再比较买剑与解除保留找其他装备。

**小原型**

- 范围：small；交互：solo
- 第一步：四格商店、刷新按钮、金币和保留标记，先做两轮即可。
- 常见坑：保留和购买必须有明确区分，避免误以为已经拥有物品。
- 可观察的试玩问题：玩家是否会主动解除不再需要的保留，而非永远占着格子？

---

## 价格试探 · `commerce-price-discovery`

> 根据顾客反应逐步找到可接受的售价，而不是直接查看标准答案。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/commerce-price-discovery/
- 标签：economy, information, risk

**规则**

玩家给待售物定价，观察顾客是否接受及情绪反馈。更高价格提高单笔收益，却可能失去成交；把观察转化为下一轮报价才形成学习循环。

**核心循环**

1. 选品并估价
2. 报出试探价格
3. 观察顾客反应
4. 调整下一次报价

**设计取舍**

- 先用低价确保成交，还是为获取上限信息承担流失？
- 一个顾客接受高价，能否代表其他顾客也接受？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 反馈分辨率 | 细分表情方便收敛价格，模糊反馈保留试探空间。 |
| 顾客差异 | 不同预算让定价无法一次求解，也增加理解成本。 |

**代表案例**

- **夜勤人**（Moonlighter）：给货架物品设置售价，根据顾客浏览时的表情判断便宜、合适或过贵，并记录价格认知。
  - 观察要点：观察货架旁的顾客表情与售卖提示；静态图可定位反馈位置，不能展示一轮完整试价。
  - 来源：[Community wiki](https://moonlighter.fandom.com/wiki/Selling_and_Reactions)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/606150/)（原图：`https://images.loopyhop.com/gameplayatlas/f2183f385c4b0fe57cbc1491.jpg`）
- **露塞提娅：道具屋经营妙方**（Recettear: An Item Shop’s Tale）：卖货时向顾客报价，观察是否接受；顾客愿付价格和预算使同一物品的成交并非只看基础价值。
  - 观察要点：观察面向单个顾客的报价框和基础价格比例；本图展示报价环节，不展示顾客最终接受范围。
  - 来源：[Community wiki](https://recettear.fandom.com/wiki/Pricing_Mechanics)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/70400/)（原图：`https://images.loopyhop.com/gameplayatlas/9e6d56f260a52d8a9e996cf1.jpg`）

**对比**

夜勤人把试探放在货架上的群体浏览中；露塞提娅把试探放在逐客交易里。

**组合建议**

组合创意：稀有矿石没有统一标价，矿工需先向不同工坊少量试卖，逐步画出各行业的需求地图。

**相关机制**：竞拍与止损报价（`commerce-auction-bidding`，商业与贸易）；债务与现金流压力（`commerce-debt-pressure`，商业与贸易）；供需驱动价格（`commerce-dynamic-market`，商业与贸易）；讨价还价（`commerce-haggling`，商业与贸易）

**上手演练**

- 情境：你不知道矿石能卖多贵，先标价 20，第一位顾客马上买走。
- 行动：你把下一块调到 30，观察新顾客的反应。
- 结果：顾客犹豫后离开，这次没收入，却缩小了可接受价格的范围。
- 下一步：结合库存与现金需要，下一轮尝试中间价或恢复低价。

**小原型**

- 范围：small；交互：solo
- 第一步：做一种商品、三类购买预算与明确的嫌贵、满意、惊喜反应。
- 常见坑：如果每次反馈直接显示答案，就没有试探；如果完全随机，又无法学习。
- 可观察的试玩问题：观察玩家是否利用前次反应调整报价，而非无规律地来回改价。

---

## 讨价还价 · `commerce-haggling`

> 在成交前主动改变报价，用反应、时机或让步换取更好条件。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/commerce-haggling/
- 标签：economy, timing, risk

**规则**

双方围绕同一件货物反复调整交易条件。玩家要在追加收益与交易破裂之间停手；即时反馈告诉玩家当前占优程度。

**核心循环**

1. 确认基础报价
2. 尝试争取优势
3. 判断继续或收手
4. 确认成交

**设计取舍**

- 已经有利润时继续压价，是否值得冒失败风险？
- 以稳妥方式尽快成交，还是投入更多操作争取上限？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 谈判容错 | 低容错让每次让步更紧张；高容错鼓励摸索。 |
| 操作要求 | 节奏判定强调手感，回合报价强调读人和估值。 |

**代表案例**

- **药剂工艺：炼金模拟器**（Potion Craft: Alchemist Simulator）：议价小游戏让玩家在移动指针经过有效区域时点击，改变成交价；可以选择何时结束。
  - 观察要点：系统参考图：顾客需求、交易台和货物处于同一界面；议价移动指针没有显示。
  - 来源：[Community wiki](https://potion-craft.fandom.com/wiki/Haggling)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1210320/)（原图：`https://images.loopyhop.com/gameplayatlas/9a7a31f03f6ba8998ce85e1a.jpg`）
- **当铺人生2**（Dealer’s Life 2）：通过出价和还价与性格不同的顾客谈判，同时判断物品真实价值与对方接受程度。
  - 观察要点：观察顾客要求出价、物品估值与输入价格如何同时出现；多轮还价需结合文字规则。
  - 来源：[Developer / store](https://store.steampowered.com/app/1343670/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1343670/)（原图：`https://images.loopyhop.com/gameplayatlas/0f2db6997bc4ae4477f1835b.jpg`）

**对比**

药剂工艺把议价做成操作挑战；当铺人生2把重点放在估价与顾客判断。

**组合建议**

组合创意：餐厅与供应商议价时，可用未来稳定订单换折扣；一次便宜采购会绑定之后几天的菜单。

**相关机制**：竞拍与止损报价（`commerce-auction-bidding`，商业与贸易）；债务与现金流压力（`commerce-debt-pressure`，商业与贸易）；供需驱动价格（`commerce-dynamic-market`，商业与贸易）；价格试探（`commerce-price-discovery`，商业与贸易）

**上手演练**

- 情境：卖家开价 100，你估计货物价值 120，但还想留钱买其他东西。
- 行动：你先报价 80，看到对方不满后让步到 90。
- 结果：卖家愿意成交；继续压价可能省钱，也可能失去交易。
- 下一步：决定接受或退出，把剩余预算带到下一笔交易。

**小原型**

- 范围：small；交互：solo
- 第一步：用固定卖家底价、有限耐心和三种报价动作做一场短谈判。
- 常见坑：让反馈能反映接近底线的程度，别把结果藏在完全不可见的随机数后面。
- 可观察的试玩问题：观察玩家在已获折扣时能否主动停手，并说明继续谈的风险。

---

## 供需驱动价格 · `commerce-dynamic-market`

> 让买卖行为改变下一次报价，市场成为会被玩家影响的系统。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/commerce-dynamic-market/
- 标签：economy, optimization, risk

**规则**

玩家观察行情后买入或卖出。市场供需随交易与生产变化，连续抛售可能压低自身利润；收入反馈同时也是下一步的市场信号。

**核心循环**

1. 观察价格与产量
2. 选择买卖方向
3. 执行交易
4. 重估改变后的市场

**设计取舍**

- 现在卖掉锁定收益，还是等待需求上升？
- 扩大产能是否会把高价市场自己做没？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 价格弹性 | 交易少量就大幅变价会强化择时，也可能鼓励短线操控。 |
| 市场共享范围 | 共享市场加强对抗，分区市场增加运输意义。 |

**代表案例**

- **外星贸易公司**（Offworld Trading Company）：资源市场随玩家买卖改变价格，玩家可选择购买廉价投入品或生产短缺资源获利。
  - 观察要点：观察左侧商品行情与同屏生产地图；单张图不证明价格如何随交易变化。
  - 来源：[Community wiki](https://offworldtradingcompany.fandom.com/wiki/Market)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/271240/)（原图：`https://images.loopyhop.com/gameplayatlas/11c2afc9d888f585f23bec4a.jpg`）
- **大航海家4**（Patrician IV）：城市商品价格随供应与需求变化；向同一城市大量出售会改变继续售卖的利润。
  - 观察要点：系统参考图：城市与港口是商品供需节点；本图没有展示逐笔买卖价格。
  - 来源：[Official manual](https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/57620/manuals/p4_manual-en.pdf?t=1730294615)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/57620/)（原图：`https://images.loopyhop.com/gameplayatlas/f9c14d0696ba149f08af9453.jpg`）

**对比**

外星贸易公司的实时共享市场让对手直接影响行情；大航海家4把价格与城市、航程连接。

**组合建议**

组合创意：矿业小镇中玩家开采过多某矿会拉低当地价格，逼迫采集路线与制造用途一起调整。

**相关机制**：竞拍与止损报价（`commerce-auction-bidding`，商业与贸易）；债务与现金流压力（`commerce-debt-pressure`，商业与贸易）；讨价还价（`commerce-haggling`，商业与贸易）；价格试探（`commerce-price-discovery`，商业与贸易）

**上手演练**

- 情境：市场急缺木材，当前每份卖 10，你手上有一批库存。
- 行动：你先卖出一小批，观察剩余需求与新报价。
- 结果：供给增加后价格下降，继续全卖的平均收益会变低。
- 下一步：决定分批等待、转卖其他商品，或接受低价尽快回笼资金。

**小原型**

- 范围：small；交互：solo
- 第一步：做两种商品、可见库存与简单的供需价格公式，每轮刷新需求。
- 常见坑：先限制价格边界和买卖差价，避免玩家靠同一循环无限套利。
- 可观察的试玩问题：大批卖出后，玩家是否理解自己压低了价格，并改变后续交易量。

---

## 地区价差运输 · `commerce-regional-arbitrage`

> 在地点之间搬运商品，赚取扣除路途成本后的差价。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/commerce-regional-arbitrage/
- 标签：economy, planning, risk

**规则**

玩家比较不同地点的进货价与卖价，选择货物和路线。运力、补给、危险和买方需求限制收益；回到港口的净利润才是真正结果。

**核心循环**

1. 发现地区价差
2. 采购并留足补给
3. 完成运输
4. 出售并核算净利

**设计取舍**

- 远处价差更大，是否覆盖多出的风险与补给？
- 装满高价值货，还是留下应急空间？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 路途开销 | 持续补给成本会淘汰表面盈利却路途过长的路线。 |
| 地区稀缺性 | 商品分布差异越大，探索新市场越有价值。 |

**代表案例**

- **无光之海**（Sunless Sea）：不同港口的商店有不同买卖品目和价格；货运收益必须考虑燃料、补给及航行风险。
  - 观察要点：系统参考图：船只接近港口与周围航道；买卖价格和航程净利润未显示。
  - 来源：[Community wiki](https://sunlesssea.fandom.com/wiki/Trade_Route_Strategies)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/304650/)（原图：`https://images.loopyhop.com/gameplayatlas/cbdab46ea579643b894c9516.jpg`）
- **大航海家4**（Patrician IV）：在汉萨城市间采购和销售商品，利用各地供应需求差异，同时管理船队与运输。
  - 观察要点：系统参考图：港口、船只和城市构成运输网络；地区价差需查交易规则。
  - 来源：[Official manual](https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/57620/manuals/p4_manual-en.pdf?t=1730294615)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/57620/)（原图：`https://images.loopyhop.com/gameplayatlas/453de836a06a01059ba8f383.jpg`）

**对比**

无光之海把路线与生存风险绑定；大航海家4更强调持续商业网络的扩张。

**组合建议**

组合创意：山区诊所急需草药，最快路线需要攀爬轻装；高价订单与携带量形成直接冲突。

**相关机制**：留住商品等下一轮再买（`allocation-shop-reservation`，商业与贸易）；竞拍与止损报价（`commerce-auction-bidding`，商业与贸易）；债务与现金流压力（`commerce-debt-pressure`，商业与贸易）；供需驱动价格（`commerce-dynamic-market`，商业与贸易）

**上手演练**

- 情境：港口甲卖盐 5，港口乙买盐 9，单趟补给要花 10。
- 行动：你装十份盐，选较安全的航线出发。
- 结果：抵达卖出收入 90，扣掉进货 50 和补给 10，净赚 30。
- 下一步：比较返程货物与下一处需求，规划下一趟净收益。

**小原型**

- 范围：small；交互：solo
- 第一步：做三个地点、三种商品、固定运力与可见路费，用菜单完成运输。
- 常见坑：先验证贸易取舍；自由航海、战斗和动态经济会把一个小机制扩成大游戏。
- 可观察的试玩问题：加入一条价差大但路费高的路线，观察玩家是否会计算净收益。

---

## 陈列与销售位置 · `commerce-shop-display`

> 让有限展示位成为销售策略，而不是把库存一股脑倒进商店。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/commerce-shop-display/
- 标签：spatial, economy, planning

**规则**

玩家选择上架哪些商品及展示位置，开店后观察销售与顾客反应。展示位和补货时间有限，未上架的库存不会自动获得同等销售机会。

**核心循环**

1. 选择本轮商品
2. 安排展示位置
3. 开店观察销售
4. 补货或更换陈列

**设计取舍**

- 展示昂贵商品提高单笔收益，还是放便宜货加快周转？
- 保护稀有商品的位置，是否值得占用更好的展示资源？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 展示位数量 | 少量位置强化选品，大量位置降低换货频率。 |
| 位置差异 | 位置有功能差异才形成布局决策，否则只是装饰。 |

**代表案例**

- **夜勤人**（Moonlighter）：货架用于出售物品；展示柜能吸引富裕顾客，并保护其中的商品不被小偷偷走。
  - 观察要点：观察店内货架、柜台和有限陈列空间；具体展示柜功能以规则来源为准。
  - 来源：[Community wiki](https://moonlighter.fandom.com/wiki/The_Moonlighter)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/606150/)（原图：`https://images.loopyhop.com/gameplayatlas/f10fdec5cc4db6720006f67f.jpg`）
- **露塞提娅：道具屋经营妙方**（Recettear: An Item Shop’s Tale）：玩家安排店内商品与装饰，决定上架的库存，再在营业时面对顾客交易。
  - 观察要点：观察柜台上的商品与顾客行走空间，理解选品必须落到实体展示位。
  - 来源：[Developer / store](https://store.steampowered.com/app/70400/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/70400/)（原图：`https://images.loopyhop.com/gameplayatlas/90ca361590ebdf1b452a6506.jpg`）

**对比**

夜勤人的展示柜直接承担客群与防盗功能；露塞提娅把陈列与店面经营整体结合。

**组合建议**

组合创意：古董店不同展台提供照明或防护，易碎高价品需要牺牲醒目的入口位置换安全。

**相关机制**：留住商品等下一轮再买（`allocation-shop-reservation`，商业与贸易）；地区价差运输（`commerce-regional-arbitrage`，商业与贸易）；限时委托交付（`commerce-timed-contracts`，商业与贸易）；自动贸易路线（`commerce-trade-route-programming`，商业与贸易）

**上手演练**

- 情境：只有两个展示位，仓库里有便宜畅销品和昂贵稀有品。
- 行动：你各摆一种，开店后留意成交速度和剩余库存。
- 结果：便宜货很快卖完，稀有品还在；展示位的占用成本变得可见。
- 下一步：决定补货畅销品，或给稀有品更多机会。

**小原型**

- 范围：small；交互：solo
- 第一步：做两格货架、四种商品和一队偏好不同的顾客，允许营业中补货。
- 常见坑：先区别位置效果与价格效果，避免玩家不知道销量变化来自哪里。
- 可观察的试玩问题：限制一次补货机会，观察玩家是否依据销量改变陈列。

---

## 识别顾客需求 · `commerce-interpret-orders`

> 从自然表达中识别需求，再用产品属性满足它。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/commerce-interpret-orders/
- 标签：information, creativity, narrative

**规则**

顾客不一定直接报出商品名，可能描述症状、口味或用途。玩家解析关键条件，选择或制作合适产品；接受、拒绝与追加报酬反馈理解是否准确。

**核心循环**

1. 听取需求
2. 提取关键属性
3. 选择或制作产品
4. 交付并观察反馈

**设计取舍**

- 满足最低要求，还是投入稀有材料完成额外偏好？
- 模糊描述有多种合理答案时，选成本低还是故事上合适的？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 描述含糊度 | 适度含糊制造推理，缺少可识别线索则变猜谜。 |
| 可接受答案数量 | 多个答案鼓励创造，唯一答案强调知识识别。 |

**代表案例**

- **药剂工艺：炼金模拟器**（Potion Craft: Alchemist Simulator）：顾客描述需要的效果，也可能提出额外限制；必需条件不满足会拒买，可选条件能提高报酬。
  - 观察要点：观察顾客提出的问题与可选药剂效果；交付需要把文字需求转成产品属性。
  - 来源：[Community wiki](https://potion-craft.fandom.com/wiki/Requests)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1210320/)（原图：`https://images.loopyhop.com/gameplayatlas/9a7a31f03f6ba8998ce85e1a.jpg`）
- **VA-11 HALL-A：赛博朋克酒保行动**（VA-11 Hall-A: Cyberpunk Bartender Action）：顾客点单可使用饮品名称或口味描述；玩家查配方调酒，提供的饮品会影响顾客反应与对话。
  - 观察要点：观察“Something small, sweet and icy”式需求与配方分类并列，让描述可以对应配方属性。
  - 来源：[Developer / store](https://store.steampowered.com/app/447530/VA11_HallA_Cyberpunk_Bartender_Action/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/447530/)（原图：`https://images.loopyhop.com/gameplayatlas/a8363bca81ffeb74beb50014.jpg`）

**对比**

药剂工艺把需求拆成效果与约束；VA-11 HALL-A让服务结果继续参与叙事。

**组合建议**

组合创意：冒险者说“想在雪山不被发现”，裁缝可在保暖、颜色和静音材料之间设计不同合格方案。

**相关机制**：竞拍与止损报价（`commerce-auction-bidding`，商业与贸易）；价格试探（`commerce-price-discovery`，商业与贸易）；目标风味评分（`cooking-judged-flavor`，烹饪）；语境推断陌生语言（`puzzles-language-decoding`，解谜）

**上手演练**

- 情境：顾客说想要清爽、不太甜的饮品，没有直接报出名字。
- 行动：你提取两个条件，从配方里选择符合口味且材料够用的一种。
- 结果：顾客接受并评价口味，反馈说明你满足了哪些要求。
- 下一步：下一位顾客给出新描述，你用已学会的属性继续匹配。

**小原型**

- 范围：small；交互：solo
- 第一步：做五种有两个明确属性的商品、六条自然语言需求和可解释的反馈。
- 常见坑：先使用人工编写的有限描述；无边界自然语言会让规则验证变困难。
- 可观察的试玩问题：顾客拒绝后，玩家能否指出遗漏的条件，并改选真正符合要求的商品。

---

## 限时委托交付 · `commerce-timed-contracts`

> 在接单之前判断能力，把生产计划与交付承诺绑定。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/commerce-timed-contracts/
- 标签：planning, time, economy

**规则**

玩家从委托中选择一项，确认数量、质量或收集条件及期限。完成制作和交付领取报酬；接得太满可能让材料、设备或日程互相冲突。

**核心循环**

1. 比较报酬与要求
2. 确认产能后接单
3. 安排生产采集
4. 期限内交付

**设计取舍**

- 高报酬难单和低风险小单，哪个更适合当前产能？
- 为赶单买材料，会不会让利润消失？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 期限宽裕度 | 短期限强调排程，长期限强调跨日资源配置。 |
| 违约代价 | 只损失机会鼓励尝试，扣信誉则要求更谨慎接单。 |

**代表案例**

- **波西亚时光**（My Time at Portia）：商会委托要求在期限内交付指定物品，完成后获得金钱、工坊声望及委托人关系收益。
  - 观察要点：系统参考图：制作图纸明确材料前置要求；委托时限和报酬不在这张图中。
  - 来源：[Community wiki](https://mytimeatportia.fandom.com/wiki/Commissions)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/666140/)（原图：`https://images.loopyhop.com/gameplayatlas/a3ec5db63fde5fc16db39b90.jpg`）
- **星露谷物语**（Stardew Valley）：特别订单可能同时要求新采集的物品与交付，任务有各自期限和奖励；库存不总能直接满足全部目标。
  - 观察要点：系统参考图：农场作物与设备展示潜在交付产能；本图不是特别订单面板。
  - 来源：[Official Stardew Valley Wiki](https://stardewvalleywiki.com/Quests#List_of_Special_Orders)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/d1a09db680adc158a543a9ef.jpg`）

**对比**

波西亚将订单接到工坊成长；星露谷特别订单常改变一段时间里的活动重点。

**组合建议**

组合创意：接受节日烟花订单后必须安排多段生产，若早交可让居民提前布置街区，反馈不只是一笔钱。

**相关机制**：留住商品等下一轮再买（`allocation-shop-reservation`，商业与贸易）；地区价差运输（`commerce-regional-arbitrage`，商业与贸易）；陈列与销售位置（`commerce-shop-display`，商业与贸易）；自动贸易路线（`commerce-trade-route-programming`，商业与贸易）

**上手演练**

- 情境：委托要求两天内交六把工具，你每天只能做四把，还缺部分材料。
- 行动：你先算材料与生产时间，确认能完成后接单并安排采购。
- 结果：生产占用了设备，但交付后获得报酬；其他订单必须等待。
- 下一步：结算剩余材料与可用时间，再选择下一张订单。

**小原型**

- 范围：small；交互：solo
- 第一步：做两台设备、三张不同期限订单和可查看的每日生产表。
- 常见坑：别靠突然改变期限制造难度；让玩家接单前就能看到主要约束。
- 可观察的试玩问题：提供一张报酬高但做不完的订单，观察玩家是否主动拒绝。

---

## 债务与现金流压力 · `commerce-debt-pressure`

> 用持续偿债目标区分“赚到钱”和“真正能支配的钱”。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/commerce-debt-pressure/
- 标签：economy, risk, progression

**规则**

玩家经营或劳动取得收入，但必须先覆盖既有债务与持续费用。剩余资金可投资提高效率；过度投资可能让下一轮现金不足。

**核心循环**

1. 查看负债与费用
2. 执行赚钱活动
3. 结算净收入
4. 选择还债或投资

**设计取舍**

- 把收入立即用于升级，还是留钱保障下次结算？
- 做安全的低收益工作，还是承担高风险争取提前脱身？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 偿还节奏 | 固定期限形成冲刺，持续扣费形成长期效率压力。 |
| 破产后果 | 可恢复的失败鼓励试策略，重置进度容易放大重复劳动。 |

**代表案例**

- **露塞提娅：道具屋经营妙方**（Recettear: An Item Shop’s Tale）：经营道具店是为了偿还父亲留下的贷款；玩家需要在还款节点筹够资金，同时维持下一阶段经营。
  - 观察要点：系统参考图：店内交易产生现金收入；截图没有显示还债期限或债务总额。
  - 来源：[Developer / store](https://store.steampowered.com/app/70400/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/70400/)（原图：`https://images.loopyhop.com/gameplayatlas/53c4d5ddb8cdaf0f31462359.jpg`）
- **迷走深空：碎舰师**（Hardspace: Shipbreaker）：拆解飞船取得的收入用于偿还巨额公司债务；工具升级支持处理更有价值的工作。
  - 观察要点：系统参考图：拆船作业是收入来源；图中未显示债务账单和结算净收益。
  - 来源：[Developer / store](https://store.steampowered.com/app/1161580/Hardspace_Shipbreaker/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1161580/)（原图：`https://images.loopyhop.com/gameplayatlas/327ef23758f66086f18c82bc.jpg`）

**对比**

露塞提娅用明确还款节点施压；碎舰师把债务作为长期劳动与成长的框架。

**组合建议**

组合创意：修理店的设备贷款允许提前还款或升级工具，玩家需要用订单记录判断哪种选择更快改善现金流。

**相关机制**：竞拍与止损报价（`commerce-auction-bidding`，商业与贸易）；供需驱动价格（`commerce-dynamic-market`，商业与贸易）；讨价还价（`commerce-haggling`，商业与贸易）；价格试探（`commerce-price-discovery`，商业与贸易）

**上手演练**

- 情境：三天后要还 100，你现在有 80，升级设备要花 50。
- 行动：你先留住还款准备金，选择能稳定赚钱的小订单。
- 结果：增长慢了一点，但结算日能够偿付，没有因现金不足中断经营。
- 下一步：还款后再估计下一期现金需要，决定何时升级。

**小原型**

- 范围：small；交互：solo
- 第一步：做七天日历、一笔到期债务、两种工作和一项提高产能的投资。
- 常见坑：先让收入、支出和到期时间清晰可见；隐藏收费只会让计划失去依据。
- 可观察的试玩问题：观察玩家是否区分总收益与可立即支付的钱，并为到期日留现金。

---

## 竞拍与止损报价 · `commerce-auction-bidding`

> 在对手不断抬价时，守住自己对标的的真实估值。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/commerce-auction-bidding/
- 标签：economy, information, risk

**规则**

玩家观察拍品与当前报价，选择加价或退出。获胜不等于盈利：支付成本必须与转售价值或战略用途比较；别人退出后才真正结算。

**核心循环**

1. 估计拍品价值
2. 设定最高出价
3. 跟价或退出
4. 兑现用途或转售

**设计取舍**

- 拍品对自己价值普通，但能否阻止对手形成优势？
- 已经投入的竞价时间，是否正在诱导自己越过止损线？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 价值不确定性 | 信息不全会放大捡漏与买贵的风险。 |
| 加价步长 | 大步长缩短竞拍，但减少细致试探空间。 |

**代表案例**

- **外星贸易公司**（Offworld Trading Company）：竞拍可争夺特殊资源、地块或专利等优势，报价要与当前经济承受能力和战略价值比较。
  - 观察要点：系统参考图：资源市场与企业竞争同时可见；没有显示正在进行的拍卖。
  - 来源：[Community wiki](https://offworldtradingcompany.fandom.com/wiki/Auction)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/271240/)（原图：`https://images.loopyhop.com/gameplayatlas/11c2afc9d888f585f23bec4a.jpg`）
- **当铺人生2**（Dealer’s Life 2）：玩家可参加拍卖获得商品，之后的经营价值取决于估价与买入成本，而不是仅仅拍下货物。
  - 观察要点：系统参考图：单件物品的属性与估值，是竞拍前估价的参考；这不是竞拍界面。
  - 来源：[Developer / store](https://store.steampowered.com/app/1343670/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1343670/)（原图：`https://images.loopyhop.com/gameplayatlas/6bbe74ca91d06ccc4426b46a.jpg`）

**对比**

外星贸易公司的竞拍直接改变比赛优势；当铺人生2更关注买入商品后的经营回报。

**组合建议**

组合创意：遗迹地图采用拍卖获取，地图价值取决于自己拥有的探险技能，让同一拍品对不同角色值不同价。

**相关机制**：价格试探（`commerce-price-discovery`，商业与贸易）；债务与现金流压力（`commerce-debt-pressure`，商业与贸易）；供需驱动价格（`commerce-dynamic-market`，商业与贸易）；讨价还价（`commerce-haggling`，商业与贸易）

**上手演练**

- 情境：拍品估值 120，当前报价 90，每次加价 10。
- 行动：你出价 100，对手跟到 110，下一次轮到你决定是否出 120。
- 结果：出 120 即使赢得拍品，也已没有预期转售利润。
- 下一步：你选择退出，保留资金等待下一件更有余量的拍品。

**小原型**

- 范围：small；交互：solo
- 第一步：做三个有参考估值的拍品和两个不同出价上限的电脑对手。
- 常见坑：先区分估值线索与真实价值；对手全知会让玩家觉得竞争不公平。
- 可观察的试玩问题：观察玩家是否会放弃已经追价多轮的拍品，而非把获胜本身当作盈利。

---

## 自动贸易路线 · `commerce-trade-route-programming`

> 把反复跑商变成可调的路线与装卸规则，管理例外而非每次下令。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/commerce-trade-route-programming/
- 标签：planning, optimization, economy

**规则**

玩家选择停靠点、货物和运输船，配置每站装卸或交易条件。船只循环执行，短缺、拥堵或风险暴露后再修改路线；自动化仍需监督。

**核心循环**

1. 确定供需地点
2. 配置停靠与货物
3. 运行一轮航线
4. 检查瓶颈并调整

**设计取舍**

- 一条长环线充分利用运力，还是多条短线提高稳定性？
- 运力不够时增加船只，还是调整装卸与停靠顺序？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 规则精度 | 可设数量和价格更灵活，但配置负担更大。 |
| 运输可预测性 | 稳定航程适合算产量，天气海盗会增加缓冲需求。 |

**代表案例**

- **纪元1800**（Anno 1800）：在贸易路线中选择岛屿、货物和船只，自动执行装卸；航路点可用于调整航行路径。
  - 观察要点：系统参考图：港口与多艘船构成航线的执行对象；装卸规则面板未显示。
  - 来源：[Developer / store](https://www.anno-union.com/devblog-your-own-trading-empire/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/916440/)（原图：`https://images.loopyhop.com/gameplayatlas/c0907e2204a03408c71c02d1.jpg`）
- **大航海家4**（Patrician IV）：船队可按配置好的城镇顺序自动贸易，玩家设置商品买卖条件，持续调整商业路线。
  - 观察要点：观察地图上的连线与右侧路线控制；航线将多个城市组织成重复执行的顺序。
  - 来源：[Official manual](https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/57620/manuals/p4_manual-en.pdf?t=1730294615)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/57620/)（原图：`https://images.loopyhop.com/gameplayatlas/63050d5d02d0f9fbd60643d3.jpg`）

**对比**

纪元常用航线维系自己的生产网络；大航海家4更突出在城市市场间持续交易。

**组合建议**

组合创意：小镇邮政让玩家设定邮件与货物混合路线，居民关系解锁近路，但过载会拖延约定送达时间。

**相关机制**：留住商品等下一轮再买（`allocation-shop-reservation`，商业与贸易）；供需驱动价格（`commerce-dynamic-market`，商业与贸易）；地区价差运输（`commerce-regional-arbitrage`，商业与贸易）；陈列与销售位置（`commerce-shop-display`，商业与贸易）

**上手演练**

- 情境：港口甲持续产木材，港口乙消耗木材，船每趟最多带十份。
- 行动：你设置在甲装十份、在乙卸货，然后返回甲。
- 结果：船开始循环，但乙消耗太慢时，货舱会带着剩余木材返程。
- 下一步：检查库存变化，调整装卸数量或增加第三个停靠点。

**小原型**

- 范围：medium；交互：solo
- 第一步：做三个港口、一艘船和装、卸、等待三个命令，用时间步模拟执行。
- 常见坑：先处理缺货、满仓和目的地不收货的例外，再加入更多船与复杂航线。
- 可观察的试玩问题：故意制造一处积压，观察玩家是否通过库存与航程记录找到原因并修改路线。

---
