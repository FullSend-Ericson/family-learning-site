# Family learning site

**English** · [中文](README.zh.md) · [Français](README.fr.md)

| Guides | English | 中文 | Français |
|---|---|---|---|
| Install, run, change | this page | [安装和运行](README.zh.md) | [Installation](README.fr.md) |
| What it can do | [Features](docs/FEATURES.md) | [功能介绍](docs/FEATURES.zh.md) | [Fonctions](docs/FEATURES.fr.md) |
| From a scanned book to questions (OCR) | [Scanning](docs/SCAN.md) | [扫描识别](docs/SCAN.zh.md) | [Numérisation](docs/SCAN.fr.md) |

A self-hosted learning site for a home network: children do exercises, parents mark them and follow progress. One Go program (standard library only), plain HTML, CSS and JavaScript without a build step, no database. What it can do: [docs/FEATURES.md](docs/FEATURES.md).

> **Framework only.** No textbooks, exam papers, courses or answers are included. The sample book has 3 exercises written for this project. Bring your own lawful content.

## 1. Install and run

| Way | What you need | Command, in the main folder |
|---|---|---|
| Go (Windows, macOS, Linux) | Go 1.24 or newer, https://go.dev/dl/ | `cd p2/dev`, then `go run .` |
| Docker | Docker with the compose plugin | `docker compose -f p2/dev/compose.yaml up` |

Open `http://localhost:8080` in a browser. Stop with Ctrl-C.

The first time:
1. Choose a PIN for the parent (at least 4 digits).
2. Add a child in the settings and give it a PIN.
3. Sign out, sign in as the child and open the sample book “Livre d’essai”.

Everything the program makes is in `run/`. Accounts and answers are in `run/records` and never go into git. To start again from nothing, stop the site and delete `run/`.

Formulas and PDF files need KaTeX, pdf.js and jsPDF, which are not included. If you have them, put them into `public/lib/` in the main folder and start again. Everything else works without them.

## 2. Deploy on a server or NAS

1. Build for Linux: `cd p2/server-go && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o exam-server .` (ARM: `GOARCH=arm64`)
2. Make a folder with `bin/exam-server`, `public/`, `private/`, an empty `data/` and `compose.yaml`. `go run . -build` in `p2/dev` makes an example in `run/site`.
3. Run `docker compose up -d` there and open `http://<server>:8765`.

**The site is made for a home network. Do not open it to the internet.** Make regular copies of `data/`: it holds all accounts and answers.

| Variable | Meaning | Default |
|---|---|---|
| `PORT` | port | 8080 |
| `APP_ROOT` | folder with `public/` and `private/` | folder of the program |
| `DATA_DIR` | where the records are kept | `APP_ROOT/data` |
| `MEDIA_DIR` | folder with course videos, read only | no videos |
| `HOME_TZ` | time zone for days and hours, for example `Europe/Paris`; set it in Docker | clock of the computer |

Your own books go into `content/public` and `content/private` in the main folder; the starter adds them. From a scanned book to questions, with three engines that check each other: [docs/SCAN.md](docs/SCAN.md).

## 3. Change the code

| What | Folder |
|---|---|
| Server: sign-in, marking, statistics, records | `p2/server-go` |
| Pages for children and parents | `p2/public` |
| Starter and sample book (an example of the book format) | `p2/dev` |
| Reading scanned books, comparing, checking, making questions | `p2/scan`, guide: [docs/SCAN.md](docs/SCAN.md) |

Stop the site and start it again after a change. Check the server with `go vet .` and `go test .` in `p2/server-go`.

Comments mention `docs/…`, `pipeline/…` and numbers such as `D-065`: internal files and decisions of the original project, not published. The Mac program for marking with AI is not included either.

## 4. Help

| Problem | What to do |
|---|---|
| All options of the starter | `go run . -h` in `p2/dev` |
| The port is in use | `go run . -port 9000` |
| `go` is not found | Install Go, then open a new terminal |
| Formulas are not drawn, no PDF | `public/lib/` is missing, see section 1 |
| A change is not visible | Stop the site, start it again, reload the page |
| Reachable on this computer only | Allow the port in the firewall and use the address of the computer instead of `localhost` |

## 5. License

Copyright (c) 2026 Ericson Gu — [AGPL-3.0](LICENSE)

**中文**：依 GNU Affero 通用公共许可证第 3 版授权。可以使用、修改、分发，也可以商用。分发本程序或改过的版本，或用改过的版本在网络上提供服务时，必须按同样的许可证向使用者提供源码，并保留版权声明。不提供任何担保。

**English**: Licensed under the GNU Affero General Public License, version 3. You may use, change and share it, also commercially. If you distribute the program or a changed version, or offer a changed version as a service over a network, you must give its users the source code under the same licence and keep the copyright notices. There is no warranty.

**Français** : Distribué sous la licence publique générale GNU Affero, version 3. Vous pouvez l’utiliser, le modifier et le partager, y compris à des fins commerciales. Si vous distribuez le programme ou une version modifiée, ou si vous proposez une version modifiée comme service sur un réseau, vous devez en fournir le code source aux utilisateurs sous la même licence et conserver les mentions de droit d’auteur. Aucune garantie n’est donnée.

只有 [LICENSE](LICENSE) 里的英文原文有法律效力。别人的组件列在 [NOTICE](NOTICE)。
Only the English text in [LICENSE](LICENSE) is legally binding. Components by others are listed in [NOTICE](NOTICE).
Seul le texte anglais de [LICENSE](LICENSE) a valeur juridique. Les composants de tiers sont énumérés dans [NOTICE](NOTICE).
