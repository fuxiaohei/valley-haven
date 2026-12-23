# 投射与弹幕（projectiles）

> 弹道、散射与投射物控制。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 朝一个方向走，朝另一个方向打 · `projectiles-independent-aim`

> 移动决定自己在哪，瞄准决定攻击去哪，两件事同时做。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/projectiles-independent-aim/
- 标签：dexterity, spatial, precision

**规则**

玩家分别控制移动方向与攻击方向，可以边后退边攻击追兵，也能绕着目标移动。敌人逼近、弹道和场地边界持续改变安全位置；玩家既要保留射线，也要避免退进死角。

**核心循环**

1. 看清威胁和可走空间
2. 移动到较安全的位置
3. 把攻击保持在目标身上
4. 按新位置重新选路线

**设计取舍**

- 直线后退容易持续命中，但身后是否还有路？
- 绕圈能保持距离，也可能把原本分散的敌人带到一起。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 移动时的攻击限制 | 完全独立便于持续绕行；减速或转向限制会制造短暂的停留风险。 |
| 场地边界与障碍 | 宽阔场地重视跟瞄，小场地会增加选路和预留退路的分量。 |

**代表案例**

- **挺进地牢**（Enter the Gungeon）：移动与瞄准分别输入，玩家可以向后移动并向前射击；教程文本明确说明可朝相反方向移动和瞄准。
  - 观察要点：系统参考图：俯视房间内可见角色、敌人、掩体与弹幕。
  - 来源：[Community wiki — transcribed tutorial strings](https://enterthegungeon.wiki.gg/wiki/Asset_strings)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/311690/)（原图：`https://images.loopyhop.com/gameplayatlas/4664dd867d0923d8098083bf.jpg`）
- **女巫**（Noita）：横向移动、跳跃／悬浮与法杖瞄准分别操作，使玩家能一边改变高度，一边朝选定方向发射法术。
  - 观察要点：系统参考图：提供本作的场景语境，不把静态画面作为本条操作过程的证明。
  - 来源：[Community wiki — game rules](https://noita.wiki.gg/wiki/Controls)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/881100/)（原图：`https://images.loopyhop.com/gameplayatlas/c8a5e0fd4b0b4582dfd2531b.jpg`）

**对比**

挺进地牢主要在平面上安排退路；Noita 还要处理上下高度与悬浮余量。

**组合建议**

组合提案：搬运战利品降低移动速度，但不降低转动准星的速度，让玩家决定继续边打边带走，还是丢下一部分货物拉开距离。

**相关机制**：抬高准星，修正抛物线落点（`projectiles-ballistic-arc`，投射与弹幕）；擦着危险边缘移动来换资源（`projectiles-graze-reward`，投射与弹幕）；借墙反弹，把攻击送到拐角（`projectiles-wall-ricochet`，投射与弹幕）；在装填窗口里再按一次（`projectiles-active-reload`，投射与弹幕）

**上手演练**

- 情境：三名追兵从左侧靠近，右边有一条窄通道。
- 行动：向右后退，同时把准星留在最接近的追兵上。
- 结果：前排追兵倒下，但角色已接近通道入口。
- 下一步：决定穿过通道继续退，还是先转向绕开另一名追兵。

**小原型**

- 范围：small；交互：solo
- 第一步：先做一个平面房间、鼠标瞄准、方向键移动和三名直线追赶的敌人。
- 常见坑：角色朝向、枪口与准星若不一致，玩家会误判发射方向。
- 可观察的试玩问题：玩家能否边退边命中，并主动为下一次后退留空间？

---

## 短暂停火，让弹着重新收拢 · `projectiles-spread-recovery`

> 连射换来更多子弹，也可能让后续射击偏得更远。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/projectiles-spread-recovery/
- 标签：precision, timing, risk

**规则**

连续射击会累积散布或后坐偏移，停火后逐步恢复。玩家观察准星扩张和弹着，决定一直压住扳机，还是分成短点射；远近距离会改变哪种节奏更划算。

**核心循环**

1. 估计目标距离和大小
2. 打一小段观察弹着
3. 继续连射或松开恢复
4. 准度恢复后重新瞄准

**设计取舍**

- 近处大目标可以承受较大散布；远处小目标是否值得少打几发换准度？
- 等准星收拢时，敌人是否会先走进掩体？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 每发累积与恢复速度 | 累积快、恢复慢会鼓励短点射；恢复太快会让停火几乎没有代价。 |
| 准星反馈 | 让准星大小对应可能落点，玩家才能把偏差归因于规则而非运气。 |

**代表案例**

- **深岩银河**（Deep Rock Galactic）：Deepcore GK2 有逐发散布与散布恢复属性，连续开火和短暂停顿会改变实际命中范围。
  - 观察要点：系统参考图：可见洞穴中的枪械与队友；静图不能验证这里讨论的武器操作及数值。
  - 来源：[Community wiki — game rules](https://deeprockgalactic.wiki.gg/wiki/Accuracy)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/548430/)（原图：`https://images.loopyhop.com/gameplayatlas/c62d268c4a224d5dd102b4f2.jpg`）
- **合成人：军团崛起**（SYNTHETIK: Legion Rising）：开发者说明准确度受移动和后坐管理影响，玩家需结合走停与扳机控制保持射击精度。
  - 观察要点：系统参考图：俯视战斗场景中可见瞄准圈、角色与障碍物。
  - 来源：[Developer article — Flow Fire Games](https://www.moddb.com/news/the-weapon-systems-in-synthetik)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/528230/)（原图：`https://images.loopyhop.com/gameplayatlas/12042c6bfa5720b7aaba586b.jpg`）

**对比**

深岩银河的例子突出散布累积与恢复；SYNTHETIK 还把移动状态纳入准确度取舍。

**组合建议**

组合提案：敌人抬枪前显示短暂射击提示，玩家利用对方准备阶段停火恢复，在敌人开枪前完成一轮精准点射。

**相关机制**：蓄力后选择放手时机（`projectiles-charged-release`，投射与弹幕）；瞬间招架（`combat-timed-parry`，战斗）；在装填窗口里再按一次（`projectiles-active-reload`，投射与弹幕）；擦着危险边缘移动来换资源（`projectiles-graze-reward`，投射与弹幕）

**上手演练**

- 情境：远处有一个小目标，连射三发后准星已变大。
- 行动：松开扳机半秒，等准星缩小后再射击。
- 结果：第二轮更集中，但目标也向出口移动了一段。
- 下一步：重新判断是否还来得及等待下一次恢复。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个固定靶、可视准星和随射击增加、随时间下降的散布值。
- 常见坑：随机散布过强会掩盖玩家输入；先保留明确的近距离命中范围。
- 可观察的试玩问题：把靶子移远后，玩家是否自发缩短连射长度？

---

## 在装填窗口里再按一次 · `projectiles-active-reload`

> 把等待装填的时间，变成一次可以争取额外收益的小判断。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/projectiles-active-reload/
- 标签：timing, dexterity, risk

**规则**

装填开始后，指针经过一个可见的成功区。玩家可在窗口内再次按键，缩短等待或强化下一轮射击；错过时按普通装填完成，或承受事先说明的惩罚。玩家要在看进度条和观察战场之间分配注意力。

**核心循环**

1. 选择开始装填的空当
2. 跟随进度条找窗口
3. 再次按键争取奖励
4. 利用新弹匣继续行动

**设计取舍**

- 周围安全时争取强化，还是在被追赶时把注意力全留给走位？
- 提前装填以准备下一次交战，是否会浪费剩余弹药或当前攻击机会？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 成功区宽度 | 宽窗口易学；窄窗口更强调熟练，但要有清楚的音画提示。 |
| 失败后果 | 只失去奖励适合初学者；延长停顿会让冒险装填更紧张。 |

**代表案例**

- **挺进地牢**（Enter the Gungeon）：取得 Cog of Battle 后，装填时在指定标记处再次按射击或装填键可立即装填，并获得下一弹匣的增益。
  - 观察要点：系统参考图：俯视房间内可见角色、敌人、掩体与弹幕。
  - 来源：[Community wiki — game rules](https://enterthegungeon.wiki.gg/wiki/Cog_of_Battle)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/311690/)（原图：`https://images.loopyhop.com/gameplayatlas/4664dd867d0923d8098083bf.jpg`）
- **合成人：军团崛起**（SYNTHETIK: Legion Rising）：先退弹匣再装填；按进度条时机再次操作可获得主动装填收益，提前退匣还会涉及剩余弹药的损失。
  - 观察要点：系统参考图：俯视战斗场景中可见瞄准圈、角色与障碍物。
  - 来源：[Developer article — Flow Fire Games](https://www.moddb.com/news/the-weapon-systems-in-synthetik)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/528230/)（原图：`https://images.loopyhop.com/gameplayatlas/12042c6bfa5720b7aaba586b.jpg`）

**对比**

挺进地牢通过道具给既有装填加一层奖励；SYNTHETIK 把退匣与主动装填放进基本武器操作。

**组合建议**

组合提案：一名玩家掩护时，另一名玩家成功装填可给双方短暂增益；队友决定是否为这次操作争取安全时间。

**相关机制**：蓄力后选择放手时机（`projectiles-charged-release`，投射与弹幕）；擦着危险边缘移动来换资源（`projectiles-graze-reward`，投射与弹幕）；在过热之前停火冷却（`projectiles-heat-pacing`，投射与弹幕）；短暂停火，让弹着重新收拢（`projectiles-spread-recovery`，投射与弹幕）

**上手演练**

- 情境：弹匣空了，装填条将经过一小块亮区。
- 行动：玩家在亮区按下第二次装填。
- 结果：装填提前完成，下一弹匣获得醒目的强化标记。
- 下一步：选择马上利用强化进攻，还是继续保留安全位置。

**小原型**

- 范围：small；交互：solo
- 第一步：先做一把武器、一个装填条和一个成功奖励，不做随机卡壳。
- 常见坑：成功区若与动画或输入延迟不一致，会让玩家觉得判定不可信。
- 可观察的试玩问题：玩家能否说明自己为何成功或失败，并在压力下决定放弃奖励？

---

## 蓄力后选择放手时机 · `projectiles-charged-release`

> 多等一会儿能换强力一击，也可能把安全出手机会等没了。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/projectiles-charged-release/
- 标签：timing, risk, precision

**规则**

按住攻击进入蓄力状态，松开后发射；蓄力改变伤害、射程或其他效果，并通过音效、光效或进度显示。玩家需要估计敌人的接近速度，在快速弱击与等待强击之间选择。

**核心循环**

1. 估计安全等待时间
2. 开始蓄力并保持瞄准
3. 选择时机释放
4. 根据命中和敌人位置再准备

**设计取舍**

- 弱敌是否值得蓄满，还是快速射击更节省暴露时间？
- 快蓄满时目标离开射线，是放弃这次蓄力还是继续追踪？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 蓄力收益曲线 | 前期就有明显收益便于灵活出手；收益集中在末段会鼓励冒险等满。 |
| 蓄力时移动限制 | 减速越多，蓄力越依赖提前选位；完全自由则更强调跟瞄。 |

**代表案例**

- **哈迪斯**（Hades）：心之弓的普通攻击可按住蓄力再松开发射，在闪光时机释放还可触发 Power Shot；不同强化会改写该规则。
  - 观察要点：系统参考图：提供本作的场景语境，不把静态画面作为本条操作过程的证明。
  - 来源：[Community wiki — game rules](https://hades.fandom.com/wiki/Heart-Seeking_Bow)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1145360/)（原图：`https://images.loopyhop.com/gameplayatlas/0a21e4b7fd5b288879c71257.jpg`）
- **深岩银河**（Deep Rock Galactic）：M1000 Classic 可进行聚焦射击，玩家需要等待聚焦；通常会支付更多单次弹药，换取强化的一发。
  - 观察要点：系统参考图：可见洞穴中的枪械与队友；静图不能验证这里讨论的武器操作及数值。
  - 来源：[Community wiki — game rules](https://deeprockgalactic.wiki.gg/wiki/M1k)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/548430/)（原图：`https://images.loopyhop.com/gameplayatlas/e4a00a31581330fef2016e14.jpg`）

**对比**

Hades 的弓加入了精准释放的时间窗口；M1000 的聚焦射击还把弹药投入放进取舍。

**组合建议**

组合提案：短射积累失衡，长蓄力消耗失衡条造成击退；玩家要先铺垫，再判断是否有时间完成终结一击。

**相关机制**：短暂停火，让弹着重新收拢（`projectiles-spread-recovery`，投射与弹幕）；瞬间招架（`combat-timed-parry`，战斗）；在装填窗口里再按一次（`projectiles-active-reload`，投射与弹幕）；擦着危险边缘移动来换资源（`projectiles-graze-reward`，投射与弹幕）

**上手演练**

- 情境：敌人将在两秒后冲到近身，蓄满需要一秒。
- 行动：玩家先蓄满一发，而没有立刻轻射。
- 结果：强击将敌人击退，重新创造了一段距离。
- 下一步：根据新距离决定再蓄一发，还是转身离开。

**小原型**

- 范围：small；交互：solo
- 第一步：先做两档威力、一个接近目标和清楚的蓄满提示。
- 常见坑：如果满蓄力在所有场合都最好，轻射会失去意义。
- 可观察的试玩问题：面对慢目标和突然贴近的目标，玩家会不会主动切换蓄力长度？

---

## 抬高准星，修正抛物线落点 · `projectiles-ballistic-arc`

> 瞄准的是未来落点，发射方向不一定正对目标。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/projectiles-ballistic-arc/
- 标签：precision, spatial, information

**规则**

投射物飞行需要时间，并会在途中下坠。玩家调整发射角度，先观察一次落点，再修正高低和提前量；目标移动或距离变化后，原来的瞄法需要重新估计。

**核心循环**

1. 估计距离和移动方向
2. 抬高或提前瞄准
3. 观察飞行与落点
4. 按偏差修正下一发

**设计取舍**

- 直接低角度出手更快，高角度能越过障碍但飞得更久。
- 先打一发校准，还是为节省弹药靠近后再射？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 飞行速度与下坠 | 下坠明显会强化距离判断；速度过慢则会让移动目标难以预测。 |
| 轨迹预览长度 | 完整预览降低计算负担；只显示前段会保留远处落点的试探。 |

**代表案例**

- **盗贼之海**（Sea of Thieves）：炮击远处目标需要抬高炮口来补偿炮弹轨迹；官方瞄准辅助说明也强调辅助声音不替玩家计算落点。
  - 观察要点：系统参考图：提供本作的场景语境，不把静态画面作为本条操作过程的证明。
  - 来源：[Official support — Rare](https://support.seaofthieves.com/articles/13407523184402-Aim-Assist-Audio-An-audio-guide-to-help-visually-impaired-players-target-other-players-and-AI-when-using-guns-and-cannons-)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1172620/)（原图：`https://images.loopyhop.com/gameplayatlas/57282c5f5db327e4a87a85c3.jpg`）
- **英灵神殿**（Valheim）：弓箭有下坠，射远处目标需要补偿弧线；它与游戏中沿直线飞行的弩矢不同。
  - 观察要点：系统参考图：提供本作的场景语境，不把静态画面作为本条操作过程的证明。
  - 来源：[Community wiki — game rules](https://valheim.fandom.com/wiki/Arbalest)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/72ba9ac6d36741355505ef43.jpg`）

**对比**

盗贼之海的炮击还发生在移动舰船上；Valheim 的弓箭让角色自己选择射击距离和站位。

**组合建议**

组合提案：用抛物线投球点亮接收器，有些必须越过墙顶，有些只能从侧面进入；玩家通过试投修正角度。

**相关机制**：朝一个方向走，朝另一个方向打（`projectiles-independent-aim`，投射与弹幕）；借墙反弹，把攻击送到拐角（`projectiles-wall-ricochet`，投射与弹幕）；蓄力后选择放手时机（`projectiles-charged-release`，投射与弹幕）；擦着危险边缘移动来换资源（`projectiles-graze-reward`，投射与弹幕）

**上手演练**

- 情境：目标在墙后，第一发砸中了墙面。
- 行动：提高发射角，保持力度不变再投一次。
- 结果：投射物越过墙，却落在目标后方。
- 下一步：决定减小力度，还是移动发射位置缩短距离。

**小原型**

- 范围：small；交互：solo
- 第一步：先做二维固定发射点、一道墙和三个距离不同的靶子，可重看上一条轨迹。
- 常见坑：镜头视角和发射点偏移容易造成准星与实际轨迹不一致。
- 可观察的试玩问题：玩家是否能根据上一次落点，有方向地修正下一次投射？

---

## 借墙反弹，把攻击送到拐角 · `projectiles-wall-ricochet`

> 墙面成为弹道的一部分，打不到的目标也可能有间接路线。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/projectiles-wall-ricochet/
- 标签：spatial, precision, creativity

**规则**

投射物碰到允许反弹的表面后改变方向，并消耗次数或能量。玩家用墙的位置与角度安排间接攻击，也要观察反弹是否把危险带回自己身边；反弹结束后重新寻找下一条路线。

**核心循环**

1. 寻找目标与可反弹墙面
2. 选择入射角度
3. 观察反弹后的路径
4. 换角度或换位置再发射

**设计取舍**

- 直射更可靠，借墙能保持掩护但路线更难判断。
- 多次反弹能扫更大范围，也可能浪费在空处或带来自伤风险。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 反弹次数与能量保留 | 次数多会放大场地几何的重要性；逐次衰减能限制无限扫场。 |
| 可反弹表面的辨识 | 材质与标记应清楚区分反弹、吸收和穿透，避免靠猜。 |

**代表案例**

- **挺进地牢**（Enter the Gungeon）：Charge Shot 发射能穿透敌人、并在墙面反弹的能量弹，玩家可用房间边界延长弹道覆盖。
  - 观察要点：系统参考图：俯视房间内可见角色、敌人、掩体与弹幕。
  - 来源：[Community wiki — game rules](https://enterthegungeon.wiki.gg/wiki/Charge_Shot)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/311690/)（原图：`https://images.loopyhop.com/gameplayatlas/4664dd867d0923d8098083bf.jpg`）
- **女巫**（Noita）：Bounce 修饰法术给兼容投射物加入碰撞反弹行为；与其他法术组合后，玩家需要重新判断反弹路径。
  - 观察要点：系统参考图：提供本作的场景语境，不把静态画面作为本条操作过程的证明。
  - 来源：[Community wiki — game rules](https://noita.wiki.gg/wiki/BOUNCE)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/881100/)（原图：`https://images.loopyhop.com/gameplayatlas/c8a5e0fd4b0b4582dfd2531b.jpg`）

**对比**

挺进地牢把反弹作为特定枪械的规则；Noita 允许把反弹加入法术组合，适用边界更需要说明。

**组合建议**

组合提案：允许玩家在战斗前吸附摆放少量反射板，用有限板件规划能绕过掩体的射线。

**相关机制**：模块吸附拼装（`building-modular-snapping`，建造）；抬高准星，修正抛物线落点（`projectiles-ballistic-arc`，投射与弹幕）；朝一个方向走，朝另一个方向打（`projectiles-independent-aim`，投射与弹幕）；地形塑造（`building-terrain-shaping`，建造）

**上手演练**

- 情境：敌人在直角墙后，正面射线被挡住。
- 行动：玩家向旁边的斜反射板开火。
- 结果：弹丸反弹到墙后，消耗一次反弹机会。
- 下一步：敌人换位后，玩家也要调整发射点而非重复原角度。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个房间、一种固定速度的弹丸和最多一次反弹，先显示路线辅助线。
- 常见坑：角落、薄墙和高速碰撞最容易让反弹结果失真。
- 可观察的试玩问题：玩家能否在第二次尝试前预测弹丸会从哪面墙离开？

---

## 让多个目标排进同一条弹道 · `projectiles-piercing-line`

> 一发不在第一个目标处停下，站位就能换来额外命中。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/projectiles-piercing-line/
- 标签：spatial, planning, optimization

**规则**

贯穿弹命中目标后继续前进，直到耗尽穿透次数、距离或能量。玩家移动到能把敌人排成一线的位置，再决定立即射击还是等队形更集中；命中顺序和衰减影响后排收益。

**核心循环**

1. 观察目标之间的相对位置
2. 调整站位形成一条线
3. 发射并查看贯穿结果
4. 趁敌人重新散开再选位置

**设计取舍**

- 先打掉前排威胁，还是等后排靠近后一起贯穿？
- 为了多打一人而绕到侧面，是否会暴露给另一组敌人？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 贯穿上限 | 上限低强调精确排队；上限高更依赖场地和敌群密度来控制收益。 |
| 逐目标伤害衰减 | 衰减明显时，玩家还要决定把谁放在第一命中位。 |

**代表案例**

- **泰拉瑞亚**（Terraria）：小丑之箭可以贯穿多名敌人，且不受重力影响；把敌人引到同一直线上能提高一支箭的覆盖。
  - 观察要点：系统参考图：提供本作的场景语境，不把静态画面作为本条操作过程的证明。
  - 来源：[Community wiki — game rules](https://terraria.wiki.gg/wiki/Jester_arrow)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/105600/)（原图：`https://images.loopyhop.com/gameplayatlas/60d2c6e96e95975f2976ab87.jpg`）
- **深岩银河**（Deep Rock Galactic）：ArmsKore Coil Gun 能穿透敌人与一定厚度的地形，并留下伤害轨迹；选线同时涉及敌人队形和地形厚度。
  - 观察要点：系统参考图：可见洞穴中的枪械与队友；静图不能验证这里讨论的武器操作及数值。
  - 来源：[Community wiki — game rules](https://deeprockgalactic.wiki.gg/wiki/Coil)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/548430/)（原图：`https://images.loopyhop.com/gameplayatlas/c62d268c4a224d5dd102b4f2.jpg`）

**对比**

泰拉瑞亚的例子重点在同线多目标；线圈枪还把地形穿透和残留伤害轨迹接到同一发攻击上。

**组合建议**

组合提案：先用低伤害推拉把敌人挤到一条通道，再消耗一枚珍贵贯穿弹；控制行动的价值由后续命中数体现。

**相关机制**：移动攻击共用行动点（`combat-action-points`，战斗）；战斗牌库循环（`combat-combat-deck-cycle`，战斗）；掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）

**上手演练**

- 情境：三个敌人散成三角形，只剩一枚贯穿弹。
- 行动：玩家侧移，引前两个敌人沿窄道追来。
- 结果：开火贯穿两人，第三人仍留在侧面。
- 下一步：根据剩余威胁选择继续引位，或换普通武器处理。

**小原型**

- 范围：small；交互：solo
- 第一步：先做三个圆形目标、一次最多命中两人的直线弹，以及命中次序标记。
- 常见坑：同一弹丸不可每帧重复伤害同一目标；命中与继续穿过的反馈要分清。
- 可观察的试玩问题：玩家是否为了第二次命中主动改变站位，而不是只提高射速？

---

## 把目标留在锁定区再开火 · `projectiles-maintain-lock`

> 先付出持续追踪的时间，再换取发射时的命中帮助。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/projectiles-maintain-lock/
- 标签：precision, time, risk

**规则**

目标进入锁定区域后开始累积锁定，离开范围、遮挡或超过时限会中断或削弱进度。玩家需保持视线并等待提示，再发射追踪弹或已分配的弹药；等待期间仍可能受到反击。

**核心循环**

1. 把目标放进锁定范围
2. 维持视线等待标记
3. 确认锁定后发射
4. 观察命中并寻找下一个目标

**设计取舍**

- 先发射少量已锁定弹药，还是多等一会儿争取完整齐射？
- 追踪高价值目标时，是否应该放弃锁定先躲开眼前攻击？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 锁定时间与范围 | 宽范围、短等待降低跟瞄负担；窄范围、长等待更强调稳定追踪。 |
| 失去目标后的保留时间 | 短暂保留能容忍小遮挡；立即清空会强化找安全射线的压力。 |

**代表案例**

- **深岩银河**（Deep Rock Galactic）：LOK-1 Smart Rifle 按住开火时给范围内敌人分配锁定标记，松开后执行射击；普通点按与锁定射击并存。
  - 观察要点：系统参考图：可见洞穴中的枪械与队友；静图不能验证这里讨论的武器操作及数值。
  - 来源：[Community wiki — game rules](https://deeprockgalactic.wiki.gg/wiki/Lok)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/548430/)（原图：`https://images.loopyhop.com/gameplayatlas/e4a00a31581330fef2016e14.jpg`）
- **泰坦陨落2**（Titanfall 2）：Archer Heavy Rocket 需要对泰坦完成锁定才能发射追踪火箭，准备攻击的时间本身会暴露玩家。
  - 观察要点：系统参考图：提供本作的场景语境，不把静态画面作为本条操作过程的证明。
  - 来源：[Community wiki — game rules](https://titanfall.fandom.com/wiki/Archer_Heavy_Rocket)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1237970/)（原图：`https://images.loopyhop.com/gameplayatlas/4ca4dafa02f15a442e13b945.jpg`）

**对比**

LOK-1 可以给多个目标分配弹药；Archer 把等待集中在单个泰坦上的一发火箭。

**组合建议**

组合提案：黑入摄像头后借它维持远处目标的锁定，但敌人发现并破坏摄像头会中断发射准备。

**相关机制**：蓄力后选择放手时机（`projectiles-charged-release`，投射与弹幕）；擦着危险边缘移动来换资源（`projectiles-graze-reward`，投射与弹幕）；短暂停火，让弹着重新收拢（`projectiles-spread-recovery`，投射与弹幕）；在装填窗口里再按一次（`projectiles-active-reload`，投射与弹幕）

**上手演练**

- 情境：目标来回穿过两根柱子，锁定条只走了一半。
- 行动：玩家向侧面移动，让目标持续处在准星范围。
- 结果：锁定完成，但自己也离开了掩护。
- 下一步：决定立即发射再撤回，还是取消攻击避开反击。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个来回移动的靶子、一个锁定圈和一根遮挡柱，先不做网络对抗。
- 常见坑：锁定成功不应被误读为必定命中；障碍和有效距离要用反馈说明。
- 可观察的试玩问题：玩家能否判断锁定为什么中断，并为了保持视线改变位置？

---

## 在过热之前停火冷却 · `projectiles-heat-pacing`

> 现在多打一会儿，可能换来之后更长的一段无法射击。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/projectiles-heat-pacing/
- 标签：timing, risk, optimization

**规则**

开火持续积累热量，松开后冷却；越过临界点会触发更长停机或其他明确惩罚。玩家观察热量和敌人状态，在主动短停与强行补完最后一击之间取舍。热量管理与弹药管理可以并存。

**核心循环**

1. 查看热量和当前威胁
2. 开火到接近临界点
3. 主动冷却或冒险继续
4. 恢复后安排下一段射击

**设计取舍**

- 敌人只剩少量生命时，是否值得让武器过热来确保击杀？
- 冷却时换副武器，还是继续保持主武器瞄准等待？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 正常冷却与过热停机差距 | 差距越大，提前停火越重要；差距太小则很难形成取舍。 |
| 临界提示 | 声音、颜色和动画共同提示接近过热，让玩家不用一直盯着仪表。 |

**代表案例**

- **深岩银河**（Deep Rock Galactic）：Lead Storm 机枪持续开火会积热，过热后需等待恢复；玩家可通过分段射击管理热量，但弹药仍然有限。
  - 观察要点：系统参考图：可见洞穴中的枪械与队友；静图不能验证这里讨论的武器操作及数值。
  - 来源：[Community wiki — game rules](https://deeprockgalactic.wiki.gg/wiki/%22Lead_Storm%22_Powered_Minigun)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/548430/)（原图：`https://images.loopyhop.com/gameplayatlas/c62d268c4a224d5dd102b4f2.jpg`）
- **泰坦陨落2**（Titanfall 2）：L-STAR 用热量限制连续射击，长时间不松手会触发过热恢复；适时松开扳机可避免进入更长停顿。
  - 观察要点：系统参考图：提供本作的场景语境，不把静态画面作为本条操作过程的证明。
  - 来源：[Community wiki — game rules](https://titanfall.wiki.gg/wiki/L-STAR)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1237970/)（原图：`https://images.loopyhop.com/gameplayatlas/4ca4dafa02f15a442e13b945.jpg`）

**对比**

深岩银河把热量与任务弹药储备叠加；Titanfall 2 的 L-STAR 更突出连续交火中的停火节奏。

**组合建议**

组合提案：塔炮有热量表，提前叫波能多拿资源，但会压缩冷却时间；玩家要看防线剩余火力再决定要不要加速。

**相关机制**：在装填窗口里再按一次（`projectiles-active-reload`，投射与弹幕）；蓄力后选择放手时机（`projectiles-charged-release`，投射与弹幕）；短暂停火，让弹着重新收拢（`projectiles-spread-recovery`，投射与弹幕）；提前叫下一波（`defense-early-wave-call`，防守）

**上手演练**

- 情境：热量已到八成，两个敌人还在靠近。
- 行动：玩家先松开扳机，绕过柱子争取冷却。
- 结果：热量下降，敌人也绕到了同一侧。
- 下一步：重新开火，并判断这轮能否在过热前结束。

**小原型**

- 范围：small；交互：solo
- 第一步：做一根热量条、正常冷却和过热锁定两种状态，配一个持续接近的靶子。
- 常见坑：不要让热量条看似线性、实际临界点却无法预测。
- 可观察的试玩问题：玩家是否会在临界前主动松手，而不是每次都等系统强制停机？

---

## 擦着危险边缘移动来换资源 · `projectiles-graze-reward`

> 安全躲开不再是唯一目标，靠近但不碰到也有收益。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/projectiles-graze-reward/
- 标签：dexterity, risk, precision

**规则**

角色外侧有一圈比受伤判定更大的擦弹区域。危险物进入这一区域而未真正命中时给予能量或其他资源，玩家再花掉资源获得反击或续航；需要清楚区分擦过、受伤和已领取奖励。

**核心循环**

1. 看清弹道与安全空隙
2. 靠近边缘而不碰到中心
3. 取得擦弹资源
4. 使用资源后寻找下一次机会

**设计取舍**

- 远离弹幕更稳，贴近弹幕能加快反击，但自己是否有足够容错？
- 资源已经够用时，继续贴近是否还值得？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 受伤区与擦弹区间距 | 间距越宽越容易学会；过窄时视觉误差会让失败难以理解。 |
| 重复计奖规则 | 同一危险只给一次奖励能避免原地刷取；持续计奖则需额外限制停留风险。 |

**代表案例**

- **擦弹反击 GM**（Graze Counter GM）：擦过敌方子弹会积累 Graze Counter 槽，再消耗它发动强力反击；官方介绍把接近危险直接接到攻击资源上。
  - 观察要点：系统参考图：弹幕战场旁显示擦弹槽与分数；单张图不能测出判定距离。
  - 来源：[Official store — Bikkuri Software](https://store.steampowered.com/app/1486440/Graze_Counter_GM/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1486440/)（原图：`https://images.loopyhop.com/gameplayatlas/d7053e51d6302cd2caf15288.jpg`）
- **东方月神夜**（Touhou Luna Nights）：把东方的擦弹机制带入横向行动，靠近敌人或弹幕而不受伤可补充资源；不同时间状态会影响具体回收效果。
  - 观察要点：系统参考图：横向战场中可见角色、攻击光束与擦弹数值。
  - 来源：[Community explanation; graze feature also confirmed by official store](https://steamcommunity.com/app/851100/discussions/0/1797403972753092270/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/851100/)（原图：`https://images.loopyhop.com/gameplayatlas/05ad75f3a8fcd3386bd3f561.jpg`）

**对比**

Graze Counter GM 主要把擦弹转成反击火力；东方月神夜把它接到角色续航与时间能力。

**组合建议**

组合提案：敌人的下一条弹道提前画出，玩家先规划擦过边缘的路线，再用赚到的能量消除下一轮的一部分弹幕。

**相关机制**：在装填窗口里再按一次（`projectiles-active-reload`，投射与弹幕）；蓄力后选择放手时机（`projectiles-charged-release`，投射与弹幕）；朝一个方向走，朝另一个方向打（`projectiles-independent-aim`，投射与弹幕）；把目标留在锁定区再开火（`projectiles-maintain-lock`，投射与弹幕）

**上手演练**

- 情境：一串慢速弹幕经过身边，能量还差一点才能反击。
- 行动：玩家向弹幕外缘靠近，不进入受伤区域。
- 结果：擦弹提示出现，能量达到反击要求。
- 下一步：玩家撤到安全处释放反击，再决定是否为下一次充能冒险。

**小原型**

- 范围：small；交互：solo
- 第一步：先做一种慢速弹、清楚可见的两圈判定，以及每颗弹只能给一次能量的规则。
- 常见坑：不能把大角色图像当作受伤范围；判定与提示不清会让擦弹显得像随机受伤。
- 可观察的试玩问题：玩家能否主动选择安全躲避或擦弹，并解释什么时候收益不值得风险？

---
