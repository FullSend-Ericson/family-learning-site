# Site d’apprentissage familial

[English](README.md) · [中文](README.zh.md) · **Français**

**Guides** : [Fonctions](docs/FEATURES.fr.md) · [Numérisation : d’un livre aux questions](docs/SCAN.fr.md)

Un site d’apprentissage à héberger chez soi, sur le réseau de la maison : les enfants font des exercices, les parents corrigent et suivent les progrès. Un seul programme Go (bibliothèque standard uniquement), des pages HTML, CSS et JavaScript sans étape de compilation, pas de base de données. Fonctions : [docs/FEATURES.fr.md](docs/FEATURES.fr.md).

> **Cadre de l’application uniquement.** Aucun manuel, sujet d’examen, cours ni corrigé n’est fourni. Le livre d’essai contient 3 exercices écrits pour ce projet. Utilisez vos propres contenus, obtenus légalement.

## 1. Installer et lancer

| Méthode | Ce qu’il faut | Commande, dans le dossier principal |
|---|---|---|
| Go (Windows, macOS, Linux) | Go 1.24 ou plus récent, https://go.dev/dl/ | `cd p2/dev`, puis `go run .` |
| Docker | Docker avec le module compose | `docker compose -f p2/dev/compose.yaml up` |

Ouvrez `http://localhost:8080` dans un navigateur. Pour arrêter : Ctrl-C.

La première fois :
1. Choisissez un code PIN pour le parent (au moins 4 chiffres).
2. Ajoutez un enfant dans les réglages et donnez-lui un code PIN.
3. Déconnectez-vous, connectez-vous comme enfant et ouvrez le « Livre d’essai ».

Tout ce que le programme produit se trouve dans `run/`. Les comptes et les réponses sont dans `run/records` et n’entrent jamais dans git. Pour repartir de zéro, arrêtez le site et supprimez `run/`.

Les formules et les PDF ont besoin de KaTeX, pdf.js et jsPDF, qui ne sont pas fournis. Si vous les avez, placez-les dans `public/lib/`, dans le dossier principal, et relancez. Tout le reste fonctionne sans eux.

## 2. Déployer sur un serveur ou un NAS

1. Compilez pour Linux : `cd p2/server-go && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o exam-server .` (ARM : `GOARCH=arm64`)
2. Créez un dossier avec `bin/exam-server`, `public/`, `private/`, un dossier `data/` vide et `compose.yaml`. Dans `p2/dev`, `go run . -build` crée un exemple dans `run/site`.
3. Lancez-y `docker compose up -d` et ouvrez `http://<serveur>:8765`.

**Le site est conçu pour un réseau domestique. Ne l’ouvrez pas sur Internet.** Sauvegardez régulièrement `data/` : ce dossier contient tous les comptes et toutes les réponses.

| Variable | Rôle | Par défaut |
|---|---|---|
| `PORT` | port | 8080 |
| `APP_ROOT` | dossier qui contient `public/` et `private/` | dossier du programme |
| `DATA_DIR` | emplacement des données enregistrées | `APP_ROOT/data` |
| `MEDIA_DIR` | dossier des vidéos de cours, en lecture seule | pas de vidéos |
| `HOME_TZ` | fuseau horaire pour les jours et les heures, par exemple `Europe/Paris` ; à définir avec Docker | horloge de l’ordinateur |

Vos propres livres vont dans `content/public` et `content/private`, dans le dossier principal ; le programme de lancement les ajoute. D’un livre numérisé aux questions, avec trois moteurs qui se contrôlent : [docs/SCAN.fr.md](docs/SCAN.fr.md).

## 3. Modifier le code

| Quoi | Dossier |
|---|---|
| Serveur : connexion, correction, statistiques, données | `p2/server-go` |
| Pages des enfants et des parents | `p2/public` |
| Programme de lancement et livre d’essai (exemple du format des livres) | `p2/dev` |
| Lire des livres numérisés, comparer, vérifier, créer les questions | `p2/scan`, guide : [docs/SCAN.fr.md](docs/SCAN.fr.md) |

Après une modification, arrêtez le site et relancez-le. Pour vérifier le serveur : `go vet .` et `go test .` dans `p2/server-go`.

Les commentaires citent `docs/…`, `pipeline/…` et des numéros comme `D-065` : ce sont des fichiers et des décisions internes du projet d’origine, non publiés. Le programme Mac de correction par IA n’est pas fourni non plus.

## 4. Aide

| Problème | Que faire |
|---|---|
| Toutes les options du programme de lancement | `go run . -h` dans `p2/dev` |
| Le port est déjà utilisé | `go run . -port 9000` |
| `go` est introuvable | Installez Go, puis ouvrez un nouveau terminal |
| Pas de formules, pas de PDF | `public/lib/` manque, voir la section 1 |
| Une modification n’apparaît pas | Arrêtez le site, relancez-le, rechargez la page |
| Accessible seulement sur cet ordinateur | Autorisez le port dans le pare-feu et utilisez l’adresse de l’ordinateur à la place de `localhost` |

## 5. Licence

Copyright (c) 2026 Ericson Gu — [AGPL-3.0](LICENSE)

**中文**：依 GNU Affero 通用公共许可证第 3 版授权。可以使用、修改、分发，也可以商用。分发本程序或改过的版本，或用改过的版本在网络上提供服务时，必须按同样的许可证向使用者提供源码，并保留版权声明。不提供任何担保。

**English**: Licensed under the GNU Affero General Public License, version 3. You may use, change and share it, also commercially. If you distribute the program or a changed version, or offer a changed version as a service over a network, you must give its users the source code under the same licence and keep the copyright notices. There is no warranty.

**Français** : Distribué sous la licence publique générale GNU Affero, version 3. Vous pouvez l’utiliser, le modifier et le partager, y compris à des fins commerciales. Si vous distribuez le programme ou une version modifiée, ou si vous proposez une version modifiée comme service sur un réseau, vous devez en fournir le code source aux utilisateurs sous la même licence et conserver les mentions de droit d’auteur. Aucune garantie n’est donnée.

只有 [LICENSE](LICENSE) 里的英文原文有法律效力。别人的组件列在 [NOTICE](NOTICE)。
Only the English text in [LICENSE](LICENSE) is legally binding. Components by others are listed in [NOTICE](NOTICE).
Seul le texte anglais de [LICENSE](LICENSE) a valeur juridique. Les composants de tiers sont énumérés dans [NOTICE](NOTICE).
