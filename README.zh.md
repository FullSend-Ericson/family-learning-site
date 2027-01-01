# 家庭学习网站

[English](README.md) · **中文** · [Français](README.fr.md)

**说明文档**：[功能介绍](docs/FEATURES.zh.md) · [扫描识别：从扫描书到题目](docs/SCAN.zh.md)

给家里局域网用的学习网站：孩子做题，家长批改、看进度。服务器是一个 Go 程序，只用标准库；网页是原生 HTML、CSS、JavaScript，没有构建步骤，也没有数据库。功能介绍见 [docs/FEATURES.zh.md](docs/FEATURES.zh.md)。

> **本仓库仅含应用框架**，不含任何教材、试卷、课程或答案。示例书里的 3 道题是为本项目自编的。请自备合法内容。

## 1. 安装和运行

| 办法 | 需要什么 | 在最外层文件夹运行 |
|---|---|---|
| Go（Windows、macOS、Linux） | Go 1.24 以上，https://go.dev/dl/ | `cd p2/dev`，再 `go run .` |
| Docker | Docker 和 compose 插件 | `docker compose -f p2/dev/compose.yaml up` |

用浏览器打开 `http://localhost:8080`。停止按 Ctrl-C。

第一次打开：
1. 设家长 PIN（至少 4 位）。
2. 在设置里添加一个孩子，设孩子的 PIN。
3. 退出，用孩子登录，打开示例书 “Livre d’essai”。

程序产生的东西都在 `run/`。账号和答题记录在 `run/records`，不会进 git。想从头来，停掉网站，删掉 `run/`。

公式和 PDF 要用 KaTeX、pdf.js、jsPDF，仓库里没有带。有的话放在最外层的 `public/lib/`，重新启动。没有它们，其他功能照常。

## 2. 部署到服务器或 NAS

1. 编译 Linux 程序：`cd p2/server-go && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o exam-server .`（ARM 用 `GOARCH=arm64`）
2. 建一个文件夹，放 `bin/exam-server`、`public/`、`private/`、空的 `data/` 和 `compose.yaml`。在 `p2/dev` 运行 `go run . -build`，会在 `run/site` 做出一个样子。
3. 在那个文件夹运行 `docker compose up -d`，打开 `http://<服务器地址>:8765`。

**网站按家里的局域网设计，不要开放到互联网。** 请定期备份 `data/`，所有账号和答题记录都在里面。

| 环境变量 | 意思 | 不写时 |
|---|---|---|
| `PORT` | 端口 | 8080 |
| `APP_ROOT` | `public/` 和 `private/` 所在的文件夹 | 程序所在的文件夹 |
| `DATA_DIR` | 记录放哪里 | `APP_ROOT/data` |
| `MEDIA_DIR` | 课程视频文件夹，只读 | 没有视频 |
| `HOME_TZ` | 按哪个时区算日期和钟点，例如 `Europe/Paris`；用 Docker 时要设 | 这台电脑的时钟 |

自己的书放在最外层的 `content/public` 和 `content/private`，启动程序会加进去。怎样把扫描书变成题目（三个引擎互相核对）：[docs/SCAN.zh.md](docs/SCAN.zh.md)。

## 3. 修改代码

| 想改 | 文件夹 |
|---|---|
| 服务器：登录、判分、统计、记录 | `p2/server-go` |
| 孩子端、家长端网页 | `p2/public` |
| 启动程序和示例书（书的格式照它写） | `p2/dev` |
| 识别扫描书、比对、核对、生成题目 | `p2/scan`，说明见 [docs/SCAN.zh.md](docs/SCAN.zh.md) |

改完停掉网站再启动。检查服务器：在 `p2/server-go` 运行 `go vet .` 和 `go test .`。

注释里的 `docs/…`、`pipeline/…` 和 `D-065` 这类编号，是原项目的内部文件和决定，没有公开。Mac 上做 AI 批改的程序也不在这里。

## 4. 帮助

| 问题 | 怎么办 |
|---|---|
| 看启动程序的全部选项 | 在 `p2/dev` 运行 `go run . -h` |
| 端口被占用 | `go run . -port 9000` |
| 找不到 `go` | 安装 Go，再新开一个终端 |
| 公式不显示、没有 PDF | 缺 `public/lib/`，见第 1 节 |
| 改了代码看不到变化 | 停掉网站，重新启动，刷新网页 |
| 只有这台电脑能打开 | 在防火墙里放行这个端口，并把 `localhost` 换成这台电脑的地址 |

## 5. 许可证

Copyright (c) 2026 Ericson Gu — [AGPL-3.0](LICENSE)

**中文**：依 GNU Affero 通用公共许可证第 3 版授权。可以使用、修改、分发，也可以商用。分发本程序或改过的版本，或用改过的版本在网络上提供服务时，必须按同样的许可证向使用者提供源码，并保留版权声明。不提供任何担保。

**English**: Licensed under the GNU Affero General Public License, version 3. You may use, change and share it, also commercially. If you distribute the program or a changed version, or offer a changed version as a service over a network, you must give its users the source code under the same licence and keep the copyright notices. There is no warranty.

**Français** : Distribué sous la licence publique générale GNU Affero, version 3. Vous pouvez l’utiliser, le modifier et le partager, y compris à des fins commerciales. Si vous distribuez le programme ou une version modifiée, ou si vous proposez une version modifiée comme service sur un réseau, vous devez en fournir le code source aux utilisateurs sous la même licence et conserver les mentions de droit d’auteur. Aucune garantie n’est donnée.

只有 [LICENSE](LICENSE) 里的英文原文有法律效力。别人的组件列在 [NOTICE](NOTICE)。
Only the English text in [LICENSE](LICENSE) is legally binding. Components by others are listed in [NOTICE](NOTICE).
Seul le texte anglais de [LICENSE](LICENSE) a valeur juridique. Les composants de tiers sont énumérés dans [NOTICE](NOTICE).
