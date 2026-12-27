# NSGo WoW 0.7.0 新模块与插件联动验收

本版新增 10 个独立工具和 40 个模式。所有新工具共享 NSGoRuntime，详细界面均按需加载。原有功能可按 [0.6.0 清单](acceptance-0.6.md)复测。升级后应有 48 个功能插件、37 个按需组件和 1 个共享运行库，共 86 个目录。

## 客户端操作

首次安装新目录后退出游戏并重新启动。在经典版和侧栏分别搜索 DBM、Cell、Plater，核对插件联动与相关工具。切换英文、简体中文和繁体中文后重新加载界面，检查入口、模式、空状态、分页和搜索提示。切换到战斗状态后，检查打开第三方命令、换装和修改追踪均被阻止。

| 工具 | 示例 | 模式 | 检查方法 |
| --- | --- | --- | --- |
| 插件联动 | `/nsbridge catalog DBM` | `installed` `loaded` `overlap` `catalog` | 默认列出已安装插件。切换“功能重叠”，核对相关模块。选择“打开原插件”只在已注册命令可用时调用，选择“打开 NSGo”启动本包工具。 |
| 技能冷却 | `/nscd bars` | `watch` `active` `bars` `remove` | 点击动作条法术，或用 /nscd add 2061 添加。最多保存 24 个，重复添加不增加数量。冷却与充能数据受限时不推断剩余时间。移除页逐个删除。 |
| 宏伟宝库 | `/nsvault next` | `all` `next` `earned` `left` | 每类只显示下一档，与原生宝库核对还需次数和已解锁总数。点击预览可获取的示例奖励，不会领取。 |
| 装备升级 | `/nsupgrade gain` | `worn` `bags` `gain` `capped` | 按可提升装等降序排列已装备与背包装备，切换轨道、装等上限和剩余等级。点击查看角色与战团记录，不会消耗货币。 |
| 套装切换 | `/nssets equip` | `sets` `missing` `items` `equip` | 使用游戏内已保存的方案。核对缺件与物品明细。脱战后在换装页 5 秒内再次点击同一完整方案才会尝试换装。切页取消确认。 |
| 声望追踪 | `/nsrep near` | `all` `near` `renown` `tracked` | 在游戏声望列表展开分组后，核对距离升级所需声望、名望进度及战团筛选。点击阵营会改变原生声望追踪。 |
| 坐骑助手 | `/nsmounts missing` | `owned` `usable` `missing` `list` | 按名称或坐骑 ID 搜索，点击查看来源，用“加入或移除”修改当前角色心愿单。原生收藏不变。关闭窗口后清除坐骑缓存。 |
| 任务线 | `/nsstory campaign` | `zone` `campaign` `todo` `route` | 在有可见任务线的地图检查战役进度。点击任务线展开步骤，筛选未完成任务。导航页点击设点，仅使用客户端提供的线索。 |
| 地图测距 | `/nscoords cursor` | `cursor` `player` `saved` `remove` | 打开世界地图，鼠标指向目标并按住 Shift 直到显示已锁定。保存或导航，继续取点解除锁定。最近 20 个点独立保存，距离按地图百分比计算，不代表码数。 |
| 聊天增强 | `/nschat font` | `windows` `font` `fade` `reset` | 点击可见聊天窗口循环字号，淡出页切换常显，恢复页还原本次登录修改前的外观。不读取或保存聊天消息。 |

## 插件联动目录

输入 `/nsbridge` 查看已安装的目录，`/nsbridge catalog` 查看全部 48 个条目，`/nsbridge overlap` 列出同时加载的原插件和相关 NSGo 工具。功能重叠仅作参考。对应工具覆盖的功能范围可能不同。点击“查看详情”下的条目可看到客户端提供的版本号。已加载的插件还会显示本次手动读取的内存占用（若可用），不含独立子模块。

“打开原插件”只调用下表中的固定入口，要求原插件加载完成、首个命令别名和处理函数匹配。实际显示的内容由原插件决定。未列入口的条目提供状态和版本检查。关闭、卸载或未加载的插件不会被主动加载。联动不会安装、停用、复制第三方插件或同步其配置。

“打开 NSGo”只调用已启用的相关模块，Cell 打开预览。单装 Bridge 也可检查外部插件。装好对应模块后可使用相关工具。

| 原插件目录 | 可验证的原生命令 | 相关工具 |
| --- | --- | --- |
| DBM-Core | `/dbm` | NSGoEncounter |
| Cell | `/cell` | NSGoCell |
| Plater | `/plater` | NSGoPlates |
| Auctionator | `/auctionator` | NSGoMarket |
| BtWQuests | `/btwquests` | NSGoStory |
| WorldQuestTracker | `/wqt` | NSGoWorld |
| AngryKeystones | `/akeys` | NSGoKeys |
| RangeDisplay | `/rangedisplay` | NSGoRange |
| MySlot | `/myslot` | NSGoSlots |
| Skada | `/skada` | NSGoMeter |
| HandyNotes | `/handynotes` | NSGoPins |
| SilverDragon | `/silverdragon` | NSGoRare |
| Mapster | `/mapster` | NSGoCoords |
| BlizzMove | `/blizzmove` | — |
| BigFoot | — | — |
| BigFootChat | — | NSGoChat |
| Bagnonium | — | NSGoInventory |
| GatherMate2 | `/gathermate` | NSGoPins |
| DialogueUI | — | NSGoDialogue |
| ItemUpgradeTip | `/itemupgradetip` | NSGoUpgrade |
| GearStatsSummary | — | NSGoStats |
| SavedInstances | — | NSGoLocks |
| MailMod | — | NSGoMail |
| MasterPlan | — | NSGoMissions |
| VenturePlan | — | NSGoMissions |
| MeetingStone | — | NSGoFinder |
| MinimalistCooldownEdge | `/mce` | NSGoCooldowns |
| WhisperPop | — | NSGoWhisper |
| TheBurningTrade | — | NSGoTrade |
| wMarker | `/wmarker` | NSGoMarks |
| RepairHelper | — | NSGoVendor |
| HPetBattleAny | `/hpq` | NSGoPets |
| BuffMaster | — | NSGoAuras |
| SellerHelper | — | NSGoVendor |
| PatronOffers | — | NSGoOrders |
| Details | — | NSGoMeter |
| BigWigs | — | NSGoEncounter |
| WeakAuras | — | NSGoAuras |
| ElvUI | — | — |
| TomTom | — | NSGoPins |
| Bagnon | — | NSGoInventory |
| OmniCC | — | NSGoCooldowns |
| Leatrix_Plus | — | — |
| TradeSkillMaster | — | NSGoMarket |
| RareScanner | — | NSGoRare |
| MountJournalEnhanced | — | NSGoMounts |
| Altoholic | — | — |
| Prat-3.0 | — | NSGoChat |

## 自动回归范围

`make test all` 检查编译、分包、共享运行库、按需加载、全部面板模式和按钮行为。新测试使用模拟数据检查命令别名不匹配、加载未完成、战斗限制、受限冷却数据、装备确认、地图取点、收藏、追踪和聊天设置恢复。真实客户端的权限、第三方插件升级后的命令和游戏内内存仍需实机验证。
