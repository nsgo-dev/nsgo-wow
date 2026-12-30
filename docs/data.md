# NSGo 离线数据与来源

任务与稀有点位的查询、索引生成、导航和界面由 NSGo 实现。游戏运行时不请求外部服务，不调用其他插件。任务和稀有地图数据只随对应工具的按需组件加载。

## 数据许可及署名

[Daniel Bates 与贡献者的 wow-completionist-data](https://github.com/danielalanbates/wow-completionist-data/tree/4cfc47b33e72770c6888ed4f9ac15a97e8e0b695) 提供经过整理的正式服任务和成就数据，原始词条由 [Warcraft Wiki 贡献者](https://warcraft.wiki.gg/) 编写。数据源还包含 Blizzard Entertainment 的《魔兽世界》客户端数据。原始条目的来源、版本、作者及权利说明见 [上游署名](https://github.com/danielalanbates/wow-completionist-data/blob/4cfc47b33e72770c6888ed4f9ac15a97e8e0b695/ATTRIBUTION.md) 和 [数据许可](https://github.com/danielalanbates/wow-completionist-data/blob/4cfc47b33e72770c6888ed4f9ac15a97e8e0b695/LICENSE-DATA)。游戏及商标权利归原权利人所有。

NSGo 仅读取该版本的公开 JSON 记录。NSGo 对任务、成就数据的改编部分沿用 [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)。改动包括筛选、去重、区域分组、坐标取舍、精度调整、提取前后置关联以及生成分块索引。两个 atlas.json 文件均包含随包署名。上游实现代码没有纳入本仓库。

## 数据范围及复现

构建使用仓库中已生成的索引。维护者可用 Python 3 及 curl 执行 `python3 tools/atlas.py --fetch`，将原始数据下载到 dist/qa/atlas 并生成索引，之后可用 `python3 tools/atlas.py` 离线重新生成。最后执行 `make test all`。

- 任务索引保留 29,480 条记录，包含 10,738 条接取、18,895 条交付和 12,255 条目标参考坐标，16,775 条含前置关联。坐标保留原数据中置信度为高或中的首个有效位置。地图 0 表示未归区。前置关联供查阅，实际可接条件还受到阵营、职业、进度、阶段等影响。英文原名用作本地化名称不可用时的后备。检索当前区域时也匹配游戏客户端能返回的本地名称。
- 稀有雷达从探索类成就提取参考点位。部分旧地图的点位置信度有限。地图上实际出现的标记和目击记录单独展示，参考点不表示目标已刷新。成就进度只在游戏返回的条件编号与索引一致时显示。
- tools/midnight.json 以成就条件顺序保存 71 个数值坐标。参考 [永歌森林](https://www.method.gg/guides/a-bloody-song-eversong-woods-rares-and-locations)、[祖阿曼](https://www.wowhead.com/guide/midnight/zulaman-rares-treasures-locations-tips-rewards)、[哈籁恩达尔](https://www.wowhead.com/guide/midnight/harandar-rares-treasures-locations-tips-rewards)、[虚影风暴](https://www.method.gg/guides/the-ultimate-predator-voidstorm-rare-locations) 及 [Coiled Isle](https://www.method.gg/guides/coiled-to-strike-coiled-isle-rares-and-locations-in-wow-midnight) 的地点记录。名称和成就编号按公开数据关联，玩家看见的本地化名称优先取自游戏。

## 首领机制

技能及职责来自游戏冒险指南。接口参考 [副本列表](https://warcraft.wiki.gg/wiki/API_EJ_GetInstanceByIndex)、[首领条目](https://warcraft.wiki.gg/wiki/API_EJ_GetEncounterInfo)、[章节关系](https://warcraft.wiki.gg/wiki/API_C_EncounterJournal.GetSectionInfo) 和 [职责及机制标志](https://warcraft.wiki.gg/wiki/API_C_EncounterJournal.GetSectionIconFlags)。用户标记保存在角色设置中。界面展示由所选难度及客户端当前可读数据决定。

## 赛季战术卡

卡片为 NSGo 自行撰写的普通及英雄难度要点，供战前分工参考。技能事实参考下列首领资料，名单按本机简体中文客户端核对。不同难度、热修与赛季变化可能影响打法。卡片由玩家选择或收起，游戏时间轴与个人关注的机制另行展示。

[盘魂者内克扎莉](https://www.icy-veins.com/wow/nekzali-raid-guide)、[陵寝哨兵](https://www.icy-veins.com/wow/entombed-sentinels-raid-guide)、[迷失的探险者](https://www.icy-veins.com/wow/lost-explorers-raid-guide)、[万毒邪祟者瓦什尼克](https://www.icy-veins.com/wow/vashnik-raid-guide)、[斯索拉克](https://www.icy-veins.com/wow/sszorak-raid-guide)、[双子毒牙](https://www.icy-veins.com/wow/twin-fangs-raid-guide)、[盘卷祭坛](https://www.icy-veins.com/wow/coiled-altar-raid-guide)、[乌拉特克](https://www.icy-veins.com/wow/ulatek-raid-guide)、[尼姆瑞莎·唤波者](https://www.wowhead.com/ptr/guide/midnight/nymrissa-wavecaller-tidebound-grotto-lair-boss-strategy-rewards)、[基希克斯](https://www.icy-veins.com/wow/kithix-raid-guide)、[鲁阿夏尔](https://www.wowhead.com/cn/dungeon-journal/midnight/luashal)、[索姆贝兰](https://www.wowhead.com/cn/dungeon-journal/midnight/thormbelan)、[普雷达萨斯](https://www.wowhead.com/cn/dungeon-journal/midnight/predaxas)、[克拉格平](https://www.wowhead.com/cn/dungeon-journal/midnight/cragpine)。
