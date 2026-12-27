# NSGo WoW

[English](README.md) · 简体中文

一个 Go 模块管理多个 WoW 正式服插件。插件共享一份 NSGoRuntime。插件逻辑、界面适配器、打包工具和测试均用 Go 编写。构建时从固定版本的 [nsgo-luavm](https://github.com/nsgo-dev/nsgo-luavm) 读取解释器，直接在 ZIP 中生成客户端需要的脚本和清单。源码树不保存 Lua 文件、脚本模板或脚本测试夹具。

## 语言

默认跟随游戏客户端，支持英文、简体中文和繁体中文，其他语言使用英文。输入 `/nswow lang enUS`、`/nswow lang zhCN` 或 `/nswow lang zhTW` 可以单独切换插件语言。`/nswow lang auto` 恢复跟随客户端。执行 `/reload` 后生效。偏好按账号保存，游戏内置的插件列表说明仍按客户端语言显示。

## 安装与使用

默认针对 Interface 120107。选取一个发行包，退出游戏后把 ZIP 里的一级文件夹解压到 `_retail_/Interface/AddOns/`。每个包都带同一份 `NSGoRuntime`，同一版本的多个包可以合并到同一目录。切换版本时建议先备份旧插件，用同一次构建的目录替换旧版。单插件包也需要启用 NSGoRuntime。插件中心和 Cell 预览需要保留各自的 `_Options` 目录。

| 发行包 | 包含的插件 |
| --- | --- |
| NSGoWoW.zip | 全部七个 |
| NSGoWoW-raid.zip | Hub、Cell、Ready、Gear、Pulse |
| NSGoWoW-daily.zip | Hub、Bags、Gear、Map、Pulse |
| NSGoCell.zip 等单包 | 指定插件及其依赖 |

完全退出并重新启动游戏，在系统插件列表中展开 **NSGo 整合包**。保持 **[NSGo] 基础库**（NSGoRuntime）启用，下面的功能插件可按角色单独勾选。关闭整合中心（Hub）不会停用其他功能。标有“选项”的组件依赖对应主插件，使用时才会加载。

### 打开整合中心

启用 Hub 后，在非战斗状态下按 **ESC → NSGo 整合包**，或输入 `/nswow`。按分类、名称或命令搜索左侧功能，点击图标后在右侧调整设置。点击「插件管理」进入系统插件列表。按 ESC 关闭面板。

整合中心的纹理由 Go 在构建时生成，面板控件、纹理和面板翻译首次使用时才加载。更新时请同时保留 `NSGoHub` 和 `NSGoHub_Options` 两个目录。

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

## 运行机制

- packages/runtime 只加载一次完整的 v2 解释器。每个插件单独创建程序状态、寄存器池、回调和私有表。插件通过全局登记表公开命令，彼此没有安全沙箱隔离。公共事件用一个框架分发，单个回调报错由客户端错误处理器接收。
- packages/grid 使用 NSGo 在打包时求解布局。Cell 的高频事件由控件层按单位合并，只有待处理时才挂接下一帧刷新。血量和资源值直接交给原生控件。Hub 界面和 Cell 预览首次使用时再加载。
- 插件入口遵循 nsgo-luavm 支持的 Go 子集。界面代码另由 internal/lower 解析并检查类型，仅支持 packages/native 点导入、简单变量、函数、条件和条件循环。用 Cat 拼接文本，Nth 取游戏 API 的指定返回值，Has 判断客户端真值。不要在适配器使用标准库、并发或任意脚本片段。
- internal/pack 根据依赖闭包组装 ZIP。所有包使用相同的运行库，避免后装的单包覆盖已经安装的模块所需的解释器功能。

## 验收

`make test` 执行静态检查、模拟客户端加载、单包合并、回调故障隔离、40 人事件合并、按需加载、命令与设置测试，检查压缩包可复现及解释器只有一份。CI 还会构建全部发行包。

实际客户端可在重新登录后先运行 `/nswow mem`，再打开 Hub 和 Cell 预览，比较加载前后读数。共享库只计一次。关闭已经加载的预览不会卸载代码。模拟客户端不能验证游戏的真实内存归属、受保护操作或界面显示效果。
