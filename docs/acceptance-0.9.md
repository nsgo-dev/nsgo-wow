# NSGo WoW 0.9.0 正式服验收记录

本次为 macOS 正式服 12.1.7.71586，单角色、简体中文、城内脱战验收，时间 2026-12-29 10:48:12。实机记录来自游戏保存的 NSGoRuntimeDB.lastAudit，未收录角色名、账户路径或聊天内容。发行包与本机安装目录的 221 个文件逐字节一致。

整包 SHA-256 为 `8b629ed9caf00e024fc3ed96df0497b298cbee38b08b7caa6a59494d2e19c9b4`。

## 结论

- `/nswow check` 注册 48/48，试开默认工具 41，失败 0。
- `/nswow audit` 共有 162 个模式，渲染 154 个，报错 0。其中 68 个有行，86 个为空。跳过 8 个会改变设置的 on/off 命令。
- 表格按模式给出渲染行数。行数包含按钮、提示、合计和空槽。0 表示该角色在本次环境下没有显示行，原因需结合相应场景确认。「跳过」表示没有执行。自动扫描不点击行或触发操作。
- 48 个模块使用 NSGo 代码和游戏提供的接口。未实现与大脚全部功能对等。首领技能策略库、离线任务与稀有坐标库等仍有差距。

## 实机与模拟测试范围

| 工具 | 命令 | 各模式行数 | 实机观察与待验项目 |
|---|---|---|---|
| 光环监控 | `/nsaura` | buffs 5 · debuffs 0 · target 0 · focus 0 | 从快捷栏打开增益，看到 5 条及剩余时长。未测受限制的战斗光环。 |
| 背包空间 | `/nsbags` | 独立入口 | 读到普通背包空位 127/140、材料包 22/40，合计 149 个空位。提醒阈值用模拟事件验证。 |
| 快捷工具栏 | `/nsbridge` | catalog 165 · modules 47 · pinned 0 · open 0 | 查找、固定增益、从按钮打开并移除。165 条含不同模式。 |
| 施法监视 | `/nscast` | units 0 · boss 0 · party 0 · raid 0 | 需要目标或队友正在施法。未验证读条及打断。 |
| Cell 团队框架 | `/nscell` | 独立入口 | 进入 40 人预览，检查 8 组并恢复 live。未组真实团队或触发施法。 |
| 聊天增强 | `/nschat` | windows 2 · font 3 · fade 3 · reset 2 | 显示两个聊天窗口，启用频道条，点说话打开空白输入框并取消，随后收起。未发送消息。 |
| 战斗状态 | `/nscombat` | live 2 · history 0 · on 跳过 · off 跳过 | 只核对当前状态，未经历战斗或切换计时器。 |
| 装备对比 | `/nscompare` | higher 0 · all 7 · lower 7 · equal 0 | 一般和较低装等有数据，未换装。 |
| 技能冷却 | `/nscd` | watch 21 · active 0 · bars 21 · remove 0 | 未配置监控时自动列出动作条的 21 个技能。冷却与充能用模拟事件验证。 |
| 地图测距 | `/nscoords` | cursor 0 · player 1 · saved 0 · remove 0 | 实测玩家坐标 63.12、72.82，开启浮条并核对后关闭。未测跨地图距离。 |
| 货币上限 | `/nscurrency` | all 0 · week 0 · near 0 · bag 0 | 游戏货币列表为空，另按 ID 1792 查到荣誉点数 0/15000。追踪确认仅模拟测试。 |
| NPC 对话 | `/nsdialog` | active 0 · offers 0 · options 0 · turnin 0 | 需与有可接或可交任务的 NPC 对话。 |
| 首领计时 | `/nsboss` | timeline 0 · boss 0 · attempts 0 | 需真实首领事件。未验证副本警报或语音，未提供逐首领策略库。 |
| 队伍筛选 | `/nsfind` | all 0 · friends 0 · recent 0 · score 0 | 需预创建队伍搜索结果，未申请入队。 |
| 装备耐久 | `/nsgear` | 独立入口 | 读到最低耐久 92%，与逐件耐久面板一致。未执行修理。 |
| 整合中心 | `/nswow` | 独立入口 | 正式服检查 48 个命令和 41 个默认工具。两套布局另有几何测试。 |
| 背包浏览 | `/nsbag` | all 31 · gear 9 · junk 7 · reagent 18 | 实机 180 格、149 个空位。点灰色筛出 7 组，和商人助手一致。拖放、排序和银行用模拟测试。 |
| 大秘境 | `/nskeys` | active 0 · key 0 · week 0 · best 0 | 需角色持有钥石、挑战记录或处于挑战中。 |
| 金币账本 | `/nsgold` | balance 5 · history 0 · session 5 · today 5 | 余额和当日汇总有行，未制造交易核对流水。 |
| 副本进度 | `/nslocks` | raid 0 · dungeon 0 · boss 0 · remaining 0 | 未见副本锁定，需有进度角色复核。 |
| 邮件管理 | `/nsmail` | inbox 0 · urgent 0 · items 0 · cod 0 | 需打开邮箱。未领取、退回或删除邮件。 |
| 地图坐标 | `/nsmap` | 独立入口 | 读取暴风城地图 #84，63.1、72.8，与坐标工具读数相符。未替换玩家导航。 |
| 拍卖追踪 | `/nsah` | owned 0 · unit 0 · bids 0 · expires 0 | 需打开拍卖行并有可见列表。未出价或上架。 |
| 团队标记 | `/nsmark` | target 1 · pull 5 · focus 1 · player 9 | 含无目标提示和操作行，未发起倒数或设置团队标记。 |
| 战斗统计 | `/nsmeter` | damage 0 · heal 0 · interrupt 0 · overall 0 | 需要系统战斗统计和战斗样本。历史及技能拆分仅模拟验证。 |
| 随从任务 | `/nsmissions` | active 0 · ready 0 · offers 0 · summary 6 | 只有汇总视图有行，未验证实际任务。 |
| 坐骑助手 | `/nsmounts` | owned 99 · usable 75 · missing 1090 · list 0 | 可见已收集、可用和未收集数据。未改变角色收藏。 |
| 制造订单 | `/nsorders` | tips 0 · npc 0 · ready 0 · expires 0 | 需制造台订单。未接单或制作。 |
| 宠物收藏 | `/nspets` | all 80 · star 3 · train 77 · trade 44 | 收藏、星标、训练和交易分类均有行。未交易。 |
| 地图笔记 | `/nspin` | zone 0 · all 0 · save 5 · remove 0 | 添加页为类别按钮。未写入玩家地图标记，坐标保存及路线用模拟测试。 |
| 姓名板增强 | `/nsplates` | status 2 · on 跳过 · off 跳过 · style 4 | 仅检查状态和样式列表，未切换实际姓名板。 |
| 性能条 | `/nspulse` | 独立入口 | 开启采样后读取 4 次样本并恢复关闭。采样记录最低 53 FPS，最高世界延迟 101 ms。 |
| 任务日志 | `/nsquest` | all 18 · watch 16 · done 8 · route 2 | 读到任务、追踪和完成分类。未改变追踪状态。 |
| 技能距离 | `/nsrange` | check 21 · party 21 · raid 21 · outside 21 | 各模式均展示相同的 21 个待选技能。未选定目标实测距离。 |
| 稀有雷达 | `/nsrare` | near 0 · zone 0 · alive 0 · closest 0 | 修正坐标报错后无可见标记。最近距离排序只用模拟标记验证。 |
| 就位确认 | `/nsready` | 独立入口 | 当前为单人，读取职责统计。没有发起就位确认。 |
| 声望追踪 | `/nsrep` | all 5 · near 5 · renown 4 · tracked 0 | 声望、接近升级和名望有行。未改追踪。 |
| 套装切换 | `/nssets` | sets 0 · missing 0 · items 0 · equip 0 | 需已有装备方案。未实际换装。 |
| 动作条审计 | `/nsslots` | diff 120 · layout 122 · save 1 · gaps 81 | 实机 41 个已用、79 个空位。点击稳固射击高亮 1 格，切回中文列表。列表另含 2 行汇总。重复技能和快照用模拟测试。 |
| 装备属性 | `/nsstats` | level 10 · wear 7 · stats 8 · weak 3 | 耐久列出 7 件，点击精简后保留各行、图标及进度。 |
| 任务线 | `/nsstory` | zone 1 · campaign 0 · todo 1 · route 1 | 有地图任务线，未验证战役或路线导航。 |
| 物品提示 | `/nstip` | status 1 · on 跳过 · off 跳过 · details 5 | 仅检查状态和可选字段。未切换玩家的提示设置。 |
| 交易核对 | `/nstrade` | both 0 · mine 0 · theirs 0 · review 0 | 须有交易窗口。未发起或确认交易。 |
| 装备升级 | `/nsupgrade` | worn 0 · bags 0 · gain 0 · capped 0 | 未读到符合条件的升级装备，需有升级轨道的物品验证。 |
| 宏伟宝库 | `/nsvault` | all 11 · next 5 · earned 1 · left 11 | 周进度视图有行，未领取奖励。 |
| 商人助手 | `/nsvendor` | review 9 · service 0 · value 9 · damaged 4 | 显示 7 组灰色物品，预估共 8 银 40 铜。未到商人处出售或修理。 |
| 密语收件箱 | `/nswhisper` | inbox 1 · on 跳过 · off 跳过 · senders 1 | 只显示记录状态，未启用私人消息记录。收件、回复草稿与清空仅模拟验证。 |
| 世界任务 | `/nsworld` | zone 0 · soon 0 · watched 0 | 当前地图未提供世界任务。需已解锁角色在有任务区域验证。 |

## 复测方法

1. 执行 `make test all`。本次通过静态检查、Go 测试、模拟客户端及打包。UI 几何检查覆盖简中、繁中和英文，两套整合中心布局。真实客户端使用简中。
2. 关闭工具并脱战，依次使用 `/nswow check`、`/nswow audit`。重载后核对 SavedVariables 中的 lastAudit.rows。-1 表示渲染失败，-2 表示切换设置或已打开的窗口被跳过。
3. 依次打开 `/nsbag grid`、`/nsvendor value` 核对灰色物品，打开 `/nsslots layout grid` 点图标再切回列表，打开 `/nsstats wear` 对比精简和展开。点击快捷栏的已固定功能，检查前后窗口层级。
4. 商人、邮箱、银行、交易、拍卖、NPC 对话和大秘境自动打开默认关闭。本次用模拟事件测试进入、离开、战斗阻止和手动接管。需要到对应场景另做实机验证。

本轮在正式服发现并修复了地图向量读取失败、部分中文字体缺字、进度条遮挡图标及多窗口内容交错。首次扫描的两项坐标错误已在后续复测消失。
