# NSGo WoW

[English](README.md) · 简体中文

一个 Go 模块管理多个 WoW 正式服插件。插件共享一份 NSGoRuntime。插件逻辑、界面适配器、打包工具和测试均用 Go 编写。构建时从固定版本的 [nsgo-luavm](https://github.com/nsgo-dev/nsgo-luavm) 读取解释器，直接在 ZIP 中生成客户端需要的脚本和清单。源码树不保存 Lua 文件、脚本模板或脚本测试夹具。

## 语言

默认跟随游戏客户端，支持英文、简体中文和繁体中文，其他语言使用英文。输入 `/nswow lang enUS`、`/nswow lang zhCN` 或 `/nswow lang zhTW` 可以单独切换插件语言。`/nswow lang auto` 恢复跟随客户端。执行 `/reload` 后生效。偏好按账号保存，游戏内置的插件列表说明仍按客户端语言显示。

## 安装与使用

默认针对 Interface 120107。选取一个发行包，退出游戏后把 ZIP 里的一级文件夹解压到 `_retail_/Interface/AddOns/`。每个包都带同一份 `NSGoRuntime`，同一版本的多个包可以合并到同一目录。切换版本时建议先备份旧插件，用同一次构建的目录替换旧版。单插件包也需要启用 NSGoRuntime。插件中心和 Cell 预览需要保留各自的 `_Options` 目录。

| 发行包 | 包含的插件 |
| --- | --- |
| NSGoWoW.zip | 全部 38 个插件 |
| NSGoWoW-raid.zip | 团队框架、战斗统计、首领计时、大秘境、组队和姓名板 |
| NSGoWoW-daily.zip | 背包、商人、账本、拍卖、订单、宠物和随从任务 |
| NSGoWoW-map.zip | 坐标、地图笔记、任务、NPC 对话和稀有目标 |
| NSGoWoW-ui.zip | 性能、动作条、姓名板、装备、提示和密语 |
| NSGoCell.zip 等单包 | 指定插件及其依赖 |

完全退出并重新启动游戏，在系统插件列表中展开 **NSGo 整合包**。保持 **[NSGo] 基础库**（NSGoRuntime）启用，下面的功能插件可按角色单独勾选。关闭整合中心（Hub）不会停用其他功能。标有“选项”的组件依赖对应主插件，使用时才会加载。

### 打开整合中心

首次进入游戏时，从 **经典图标版** 和 **深色侧栏版** 中选择一种界面。升级后尚未选择过布局的账号也会看到引导。战斗中会延后显示。选择「稍后选择」后，本次登录期间不再自动弹出，重新加载界面后可以再次选择。

两种界面共享同一份插件设置。点击窗口顶部的「切换界面」或输入 `/nswow setup` 重新选择。也可输入 `/nswow dark` 或 `/nswow classic` 直接切换，无需重载。布局和缩放按账号保存，插件的角色设置保持原样。选择页可调整 75% 至 130% 的缩放，实际大小受屏幕限制。在深色版中可滚轮翻页，拖动底部滑块并松开鼠标即可调整面板大小。

启用 Hub 后，在非战斗状态下按 **ESC → NSGo 整合包**，或输入 `/nswow`。按分类、名称或命令搜索左侧功能，选中插件后在右侧调整设置。点击「插件管理」进入系统插件列表。按 ESC 关闭面板。

两种布局共用一张 1024 × 512 纹理图集。Go 在构建时将[浮空城插画](internal/skin/observatory.png)、线稿图标、预览图和控件合并，首次打开时按需加载。插画通过 EveryAPI 的 gpt-image-2 [生成](internal/skin/observatory.txt)，构建和游戏运行都不需要生图服务或密钥。更新时请同时保留 `NSGoHub` 和 `NSGoHub_Options` 两个目录。

| 插件 | 命令 | 功能 |
| --- | --- | --- |
| Hub | `/nswow`、`list`、`mem` | 打开模块、检查加载状态、按模块列出内存并汇总 |
| Cell | `/nscell`、`help`、`mem` | 显隐团队框架、查看命令、分别显示主体与预览和共享库内存 |
| Ready | `/nsready`、`start` | 查看职责和就位情况，仅队长或助理可手动发起确认 |
| Gear | `/nsgear` | 最低耐久低于 20% 时提醒，恢复后可再次触发 |
| Bags | `/nsbags` | 普通包空位少于 5 格时提醒，材料包单独统计 |
| Map | `/nsmap`、`save`、`show`、`clear` | 查看坐标，为当前角色保存、查看或清除一个位置 |
| Pulse | `/nspulse`、`on`、`off`、`reset` | 可拖动的帧率、本地与世界延迟、时钟，每两秒更新，关闭即停 |

Cell 可以独立于第三方团队框架使用。左键选中，右键菜单。输入 `/nscell 5`、`/nscell 20`、`/nscell 40` 打开模拟团队，`/nscell live` 退出。进入战斗自动关闭预览，战斗中保留当前安全按钮，脱战后重新排列。

- `/nscell sort` 切换组内职责排序，`power` 和 `percent` 控制资源条和血量百分比。
- `/nscell lock` 锁定位置，`reset` 重置位置和缩放，`small`、`normal`、`large` 切换大小。
- `/nscell bind shift1 2061` 设置 Shift 加左键施法。支持 shift、ctrl、alt 搭配 1 或 2。法术 ID 写 0 可清除，`/nscell bind` 列出绑定。

## 工具面板

在整合中心切换分类，或使用下表中的命令。输入 `/nsmeter heal` 直接查看治疗，输入 `/nsbag 矿石` 搜索背包，输入 `/nspin 45 32 集合点` 保存当前位置所在地图的坐标。每个窗口可以拖动，同时打开多个工具时可分别查看。按 Esc 或在对应命令后加 `hide` 关闭窗口。

**使用范围**　各模块独立实现常用功能。首领时间轴最多列出接下来的 9 个客户端事件。战斗统计取自游戏的统计面板。地图按当前区域和已知标记工作。拍卖、制造订单、队伍和邮件需要先在游戏内打开相应界面并加载数据。整包没有逐首领战术脚本、跨服历史物价、完整采集点或任务链数据库。

**操作和隐私**　商人服务要在 5 秒内再次点击同一行，使用个人金币修理或出售全部灰色物品。背包变动、切换模式或关闭窗口会取消确认。交易、任务派遣和订单均只读。装备对比按相同装备类型的最低已穿戴装等计算，未判断职业适用性。动作条快照只供对比。密语记录默认关闭，开启后仅在内存保留最近 30 条普通密语。关闭窗口不会停止记录，使用 `/nswhisper off` 停止并清空。

### 战斗增强

| 功能 | 命令 | 参数 | 用途 |
| --- | --- | --- | --- |
| 光环监控 | `/nsaura` | `buffs` `debuffs` `target` | 查看自身增益、减益和目标减益，显示可读取的剩余时间 |
| 施法监视 | `/nscast` | `units` `boss` | 查看玩家、目标、焦点及首领的读条和引导 |
| 战斗状态 | `/nscombat` | `live` `history` `on` `off` | 战斗计时、屏幕提示与近期战斗时长 |
| 首领计时 | `/nsboss` | `timeline` `boss` `attempts` | 首领时间轴、生命值与战斗计时 |
| 战斗统计 | `/nsmeter` | `damage` `heal` `interrupt` `overall` | 当前伤害、治疗、打断和全程伤害排名 |
| 姓名板增强 | `/nsplates` | `status` `on` `off` | 为姓名板附加血量百分比，点击启用后生效 |
| 技能距离 | `/nsrange` | `check` `party` | 输入 /nsrange 法术ID 检查目标及焦点的技能距离 |

### 组队团队

| 功能 | 命令 | 参数 | 用途 |
| --- | --- | --- | --- |
| 队伍筛选 | `/nsfind` | `all` `friends` `recent` `score` | 按好友、发布时间或评分过滤系统预创建队伍 |
| 大秘境 | `/nskeys` | `active` `key` `week` | 计时、死亡罚时、钥石及本周通关 |
| 副本进度 | `/nslocks` | `raid` `dungeon` `boss` | 副本锁定、已击败首领和重置倒计时 |
| 团队标记 | `/nsmark` | `target` `pull` | 点击一行标记当前目标或发起团队倒数 |

### 日常工具

| 功能 | 命令 | 参数 | 用途 |
| --- | --- | --- | --- |
| 装备对比 | `/nscompare` | `higher` `all` `lower` | 按部位对比背包与身上装备的装等。点击查看物品。 |
| 货币上限 | `/nscurrency` | `all` `week` `near` `bag` | 输入 /nscurrency 名称 搜索已展开的货币，可查看周上限和背包追踪。 |
| 背包浏览 | `/nsbag` | `all` `gear` `junk` `reagent` | 按物品名搜索，筛选装备和灰色物品，点击查看详情 |
| 金币账本 | `/nsgold` | `balance` `history` | 角色余额、收入、支出与最近 40 笔变动 |
| 邮件管理 | `/nsmail` | `inbox` `urgent` `items` `cod` | 查看即将到期邮件、附件及付款取件金额 |
| 拍卖追踪 | `/nsah` | `owned` `unit` `bids` `expires` | 查看自己的拍卖、单价、出价与到期时间 |
| 随从任务 | `/nsmissions` | `active` `ready` `offers` | 查看要塞、船坞、职业大厅、阵营与盟约任务。仅供查看。 |
| 制造订单 | `/nsorders` | `tips` `npc` `ready` `expires` | 查看已加载订单的佣金和剩余时间，筛选 NPC 订单。仅供查看。 |
| 宠物收藏 | `/nspets` | `all` `star` `train` `trade` | 用 /nspets 名称 搜索宠物。按收藏、待练级或可交易筛选。 |
| 交易核对 | `/nstrade` | `both` `mine` `theirs` | 核对交易双方的金币、物品和数量 |
| 商人助手 | `/nsvendor` | `review` `service` | 查看灰色物品和修理费，在商人处点击操作并确认 |

### 地图任务

| 功能 | 命令 | 参数 | 用途 |
| --- | --- | --- | --- |
| NPC 对话 | `/nsdialog` | `active` `offers` `options` | 查看当前 NPC 的选项和任务进度，点击已接任务切换追踪。 |
| 地图笔记 | `/nspin` | `zone` `all` `save` `remove` | 点击记录导航。输入 /nspin 45 32 名称 添加坐标。 |
| 任务日志 | `/nsquest` | `all` `watch` `done` `route` | 点击切换任务追踪，在导航页点击任务设置路线 |
| 稀有雷达 | `/nsrare` | `near` `zone` `alive` | 显示客户端可见的稀有、宝箱和地图事件，点击导航 |
| 世界任务 | `/nsworld` | `zone` `soon` `watched` | 当前区域世界任务、剩余时间与点击导航 |

### 界面增强

| 功能 | 命令 | 参数 | 用途 |
| --- | --- | --- | --- |
| 动作条审计 | `/nsslots` | `diff` `layout` `save` | 保存 120 格快照并比对变动，不覆盖动作条 |
| 装备属性 | `/nsstats` | `level` `wear` `stats` | 逐件查看装等、耐久、副属性和基础属性 |
| 物品提示 | `/nstip` | `status` `on` `off` | 可选在物品提示框显示编号、装等和持有数量 |
| 密语收件箱 | `/nswhisper` | `inbox` `on` `off` | 手动开启，仅在本次登录保留 30 条密语。点击查看，关闭记录即清除。 |

## 构建

使用 go.mod 指定的 Go 工具链，在仓库根目录执行。发布文件写入 dist，使用者无需安装 Go 或额外的动态库。

```sh
make test
make list
make build
make all
make addon ID=NSGoCell
make profile NAME=daily
```

`make build` 只生成整包，`make all` 同时生成整包、全部预设包与单包。也可直接运行 `go run ./cmd/wowpack all`。

## 新增插件

```sh
make new ID=NSGoHello CMD=nshello
make test
make addon ID=NSGoHello
```

脚手架会创建以下三个文件。整包自动发现新目录，预设包在 suite.json 的 profiles 中选择成员。

| 路径 | 职责 |
| --- | --- |
| addons/NSGoHello/addon.json | 标题、分类、描述、版本、无斜线命令名、可选的 requires 依赖数组和 action 默认参数 |
| addons/NSGoHello/main.go | 通过 packages/api 注册事件和命令，编译为 VM 指令 |
| addons/NSGoHello/view/main.go | 使用 packages/native 的 Go 接口实现控件、游戏 API 调用和事件适配 |

在 addon.json 的 `icon` 字段填写游戏内置图标名（如 `INV_Misc_Bag_08`），在各语言文件中用 `listTitle` 定义系统插件列表中的显示名。打包工具自动设置整包分类和分组。

可选的 `locales/enUS.json` 定义英文词条。`zhCN.json` 和 `zhTW.json` 提供翻译，分类和说明的英文原文取自 addon.json。界面用 `L("key")`，VM 通知用 `api.Notify("key")`。缺少翻译时回退到英文。

可选的 `options/main.go` 生成按需加载的独立组件。父插件负责在需要时请求加载。插件目录名以 NSGo 加大写字母开头，只用英文字母和数字。命令以 ns 开头，只用小写字母和数字。构建器拒绝命令冲突、缺失依赖和依赖环。

使用通用工具面板时，在 addon.json 声明一至四个 `modes`，为每个模式和 `empty` 提供翻译。在 VM 入口调用 `api.Panel()`，用 `api.RefreshOn` 声明窗口可见时需要的事件。参见 NSGoInventory。共享运行库复用关闭的面板，每个窗口只创建九行。只注册面板的模块在入口返回后可释放 VM 执行状态。

## 运行机制

- packages/runtime 只加载一次完整的 v2 解释器。每个插件单独创建程序状态、寄存器池、回调和私有表。插件通过全局登记表公开命令，彼此没有安全沙箱隔离。公共事件用一个框架分发，单个回调报错由客户端错误处理器接收。
- packages/grid 使用 NSGo 在打包时求解布局。Cell 的高频事件由控件层按单位合并，只有待处理时才挂接下一帧刷新。血量和资源值直接交给原生控件。Hub 界面和 Cell 预览首次使用时再加载。
- 插件入口遵循 nsgo-luavm 支持的 Go 子集。界面代码另由 internal/lower 解析并检查类型，仅支持 packages/native 点导入、简单变量、函数、条件和条件循环。用 Cat 拼接文本，Nth 取游戏 API 的指定返回值，Has 判断客户端真值。不要在适配器使用标准库、并发或任意脚本片段。
- internal/pack 根据依赖闭包组装 ZIP。所有包使用相同的运行库，避免后装的单包覆盖已经安装的模块所需的解释器功能。

## 验收

`make test` 执行静态检查、模拟客户端加载、单包合并、回调故障隔离、40 人事件合并、按需加载、命令与设置测试，检查压缩包可复现及解释器只有一份。CI 还会构建全部发行包。

实际客户端可在重新登录后先运行 `/nswow mem`，再打开 Hub 和 Cell 预览，比较加载前后读数。共享库只计一次。关闭已经加载的预览不会卸载代码。模拟客户端不能验证游戏的真实内存归属、受保护操作或界面显示效果。
