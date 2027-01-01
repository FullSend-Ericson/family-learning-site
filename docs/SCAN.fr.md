# D’un livre numérisé aux questions du site : lire, comparer, vérifier

[← Page principale](../README.fr.md) · [English](SCAN.md) · [中文](SCAN.zh.md) · **Français**

Voici la méthode réellement utilisée par le projet d’origine, rédigée sans dépendre d’un livre particulier. Les programmes sont dans `p2/scan/`. **N’utilisez que des livres que vous avez le droit d’utiliser.** Les pages, les lectures et les réponses restent dans `run/scan/` et `content/` ; elles ne vont jamais dans git et ne doivent pas être mises en ligne.

## 1. Le déroulement

| Étape | Qui | Commande |
|---|---|---|
| 1. Trois moteurs lisent chaque page | cet ordinateur | `read` |
| 2. Le brouillon est comparé aux deux autres, mot par mot, nombre par nombre | cet ordinateur | `compare` |
| 3. On introduit des erreurs exprès : combien sont trouvées ? | cet ordinateur | `selftest` |
| 4. Chaque différence est jugée sur un petit extrait de l’original | une IA ou une personne | `batch`, `score` |
| 5. Le brouillon devient des questions | une IA ou une personne | règles : [BOOK.md](../p2/scan/BOOK.md) |
| 6. Questions et réponses sont de nouveau comparées au livre ; les calculs sont refaits | cet ordinateur et une IA | `verify`, `maths` |
| 7. Le livre pour le site, avec les images de la page d’origine | cet ordinateur | `build` |
| 8. 50 questions tirées au sort, comparées au livre | une personne | `sample` |

Six principes :
1. **Le PDF d’origine est seulement lu.**
2. **Le moteur qui a fait le brouillon ne peut pas se vérifier lui-même.** Le programme refuse.
3. **Les moteurs signalent les endroits douteux. Ils ne décident pas et ne votent pas.** Deux moteurs peuvent faire la même erreur, et ils corrigent sans le dire les coquilles du livre. Seule l’image de l’original décide.
4. **Celui qui juge ne sait pas quelle lecture est le brouillon**, et quelques endroits dont la réponse est connue sont mêlés aux autres.
5. **Si un calcul et le corrigé diffèrent, on ne change pas simplement la réponse.** On regarde d’abord la question et la réponse dans le livre.
6. **Ce qui n’a pas été vérifié est signalé comme tel.** Ce qui est illisible revient à une personne ; on ne devine pas.

## 2. Les outils

Toute la lecture se fait sur votre ordinateur ; aucune page n’est envoyée. Seuls les images et les textes que vous confiez à une IA en ligne aux étapes 4 et 5 partent chez l’entreprise concernée.

| Outil | Utilisation | Points faibles |
|---|---|---|
| PyMuPDF (moteur `text`) | texte déjà présent dans le PDF ; images des pages, découpe | une numérisation ne contient pas de texte |
| Surya (`surya`) | le brouillon : formules, tableaux, colonnes, place des figures | perd les barres de simplification, les cadres autour des réponses, les ★ ; se trompe parfois sur un exposant ou l’indice d’une racine |
| Apple Vision (`vision`) | vérifier les mots ; rapide, bon avec les accents | peu fiable pour les formules ; perd les blancs à remplir |
| LightOnOCR (`lighton`) | vérifier les mots et les formules | ne donne pas les emplacements ; se répète parfois sans fin, ces pages sont signalées |
| Whisper | transcrire les enregistrements | saute des passages : comparer avec la transcription imprimée |
| Une IA capable de lire des images, par exemple Claude | juger les extraits, rédiger les questions, refaire les calculs | payant ; les images quittent votre ordinateur |

Répartition :

| Livre | Brouillon | Vérifié par |
|---|---|---|
| Mathématiques | `surya` | `lighton` pour les formules et les mots, `vision` pour les mots et les nombres |
| Langues | `surya` ou `vision` | les deux autres |
| PDF contenant du texte | `text` | `vision`, `lighton` |

## 3. Installation

L’ensemble ne fonctionne que sur un Mac avec puce Apple (macOS 14 ou plus récent) et 15 Go d’espace libre.

```
brew install uv llama.cpp ffmpeg
p2/scan/install.sh
```

Sans Homebrew, installez-le d’abord : https://brew.sh. Le script télécharge uniquement depuis les sources officielles et demande une fois votre accord ; s’il est interrompu, relancez-le, il continue. À la fin, il lit une page d’essai ; `p2/scan/scan.sh check` le refait à tout moment.

- Seulement l’essentiel : `p2/scan/install.sh basic` (sans LightOnOCR ni Whisper).
- Tout est installé dans `~/.family-learning-scan` ; supprimez ce dossier pour désinstaller. Autre emplacement : variable `SCAN_HOME`.
- Linux devrait pouvoir utiliser `text` et `surya` ; cela n’a pas été essayé. Windows n’est pas pris en charge.

## 4. Lire et comparer

Lancez tout depuis le dossier principal.

```
p2/scan/scan.sh read ~/Books/book.pdf --name book --engine surya,vision,lighton --lang fr,en --pages 5-20
p2/scan/scan.sh compare book --draft surya --with vision,lighton
p2/scan/scan.sh selftest book --draft surya --with vision,lighton
```

- **Travaillez chapitre par chapitre.** Les pages lues sont conservées ; après une interruption, la lecture reprend où elle en était.
- Le brouillon est `run/scan/book/draft-surya.md`.
- `compare` travaille dans les deux sens : ce qui est mal lu, ce qui manque, ce qui est en trop. Viennent d’abord les différences de nombres, de signes et d’égalités, et les endroits où tous les moteurs contredisent le brouillon. Un simple changement d’ordre n’est pas une différence. Le résultat est `compare/report.html`, avec une image de chaque endroit.
- `selftest` modifie des nombres, des lettres et des signes, supprime des mots et des lignes dans une copie en mémoire, et indique combien de ces erreurs sont trouvées. **C’est la part des erreurs trouvées, pas la part du texte qui est juste.** En dessous de 95 %, prenez un autre moteur ou une meilleure numérisation.

Ne sont pas comparés : la ponctuation, les majuscules, la mise en page.

## 5. Une IA juge les extraits à l’aveugle

```
p2/scan/scan.sh batch book
p2/scan/scan.sh score book 1
```

1. `batch` crée un dossier de 50 endroits, plus environ un dixième dont la réponse est connue. Chacun a une image de l’original et les différentes lectures dans un ordre aléatoire, sans le nom du moteur.
2. Donnez [JUDGE.md](../p2/scan/JUDGE.md) et ce dossier à une IA capable de lire des images, ou jugez vous-même. Les réponses vont dans `answers.json`. **Elle ne doit pas voir `compare/keys/` ni `items.json`.**
   Avec Claude Code, vous pouvez dire : « Juge run/scan/book/compare/batch-01 selon les règles de p2/scan/JUDGE.md. N’ouvre que ce dossier. »
3. `score` regarde d’abord les endroits connus. **Plus d’une erreur, et tout le lot est annulé** : supprimez `answers.json` et recommencez.
4. Si le lot est accepté, `compare/fixes.md` indique les erreurs du brouillon, les coquilles du livre et ce qui est illisible. Le programme ne modifie jamais le brouillon ; c’est vous qui décidez et corrigez.
5. Répétez `batch` jusqu’à ce qu’il ne reste rien.

Quand la même erreur de lecture d’un même moteur a été jugée trois fois, elle devient une règle (`run/scan/misreads.json`) et n’est plus signalée, à condition qu’un autre moteur lise la même chose que le brouillon. Les nombres et les signes ne deviennent jamais une règle. Ce qui a été écarté se trouve dans `compare/taken-away.json`.

## 6. Rédiger les questions et vérifier encore

Donnez [BOOK.md](../p2/scan/BOOK.md), le brouillon corrigé et les images des pages à une IA ; elle écrit `questions.json`. Ensuite :

```
p2/scan/scan.sh verify book questions.json --answers answers
p2/scan/scan.sh maths questions.json --own own.json
p2/scan/scan.sh figures book
```

Après `--answers` vient le nom du corrigé, à lire d’abord avec `read` ; si les réponses sont dans le même PDF, donnez le même nom.

| Vérification | Comment | Trouve surtout |
|---|---|---|
| Structure | numéros sans trou, autant de réponses que de blancs, la réponse figure parmi les choix | questions manquantes, réponses décalées |
| À l’endroit | chaque phrase doit se trouver mot pour mot sur sa page | mots et nombres faux |
| À l’envers | chaque mot de la page doit se trouver dans les questions | questions et phrases oubliées |
| Réponses | chaque réponse doit se trouver dans le corrigé | réponses fausses |
| Phrases complétées | lisez `filled.md` : chaque phrase avec sa réponse | réponses décalées, phrases absurdes |
| Calculs | chaque a = b = c est recalculé | signes moins perdus, exposants faux |
| Nouvelle résolution | une autre IA ne voit que les questions, les résout, puis on compare | nombres faux dans une question, réponses fausses |
| Figures | découpées dans le PDF d’origine ; l’encre qui touche le bord est signalée | figures coupées |

Lisez les listes « différent » et « introuvable » **jusqu’à la dernière ligne** : les vraies erreurs s’y trouvent souvent. Regardez vous-même les indications d’une figure (longueurs, lettres) : elles peuvent être hors de la découpe.

## 7. Dans le site

```
p2/scan/scan.sh build questions.json --scan book
cd p2/dev && go run .
```

Le livre va dans `content/` ; le programme de lancement le place à côté du livre d’essai. Pour un serveur, copiez le contenu de `content/public` et `content/private` dans les dossiers du même nom.

`--scan` ajoute les images « Page du livre ». Si une image contient un autre texte, seul le parent la voit, pas l’enfant ; le programme en donne la liste. **Parcourez aussi les images vous-même, pour être sûr qu’aucune ne montre une réponse.**

`build` crée deux types : textes à trous et choix multiple. Pour les autres types du site, suivez `p2/public/js/22-ex-view.js` et le livre d’essai. Les manuels de mathématiques (`public/mathbooks`) ont un autre format ; aucun programme n’est fourni ici pour eux.

## 8. Accepter le livre, et après

1. `p2/scan/scan.sh sample questions.json` tire 50 questions au sort. Une personne les compare au livre. Aucune IA ne les regarde avant, et on n’en échange aucune.

| Erreurs | Que faire |
|---|---|
| 0 | le livre est terminé ; on ne le compare plus en entier |
| 1 ou 2 | corriger, chercher le même type d’erreur, terminé |
| 3 ou plus | s’arrêter et chercher la cause |

2. **Coquilles du livre** : le site donne la forme correcte, avec sous la question une note qui ne révèle pas la réponse.
3. **Plus tard** : si quelque chose semble faux, l’enfant ouvre « Page du livre », puis « Signaler ». Comparez avec le livre : le site se trompe, le livre se trompe, ou le site a raison. Faites une sauvegarde avant de corriger. Les notes déjà obtenues ne sont pas changées automatiquement.

Enregistrements : `p2/scan/scan.sh audio file.mp3 --lang fr` écrit le texte et les sous-titres ; comparez-les avec la transcription imprimée.

### Erreurs de lecture réellement rencontrées

| Livre | Lu comme | Trouvé par |
|---|---|---|
| √s | √5 | comparaison formule par formule |
| 2/5 | 2/3 | l’image |
| 3/B | 3/2 | le calcul |
| signe moins devant une réponse | perdu | nouvelle résolution |
| racine cinquième | racine quatrième | l’image agrandie |
| (x+2) | (x²+2) | l’image |
| question 3, réponse 1-4-5-7 | 31-4-5-7 | vérification réponse par réponse |

### Ce qui n’est pas trouvé

- Les endroits mal numérisés que tous les moteurs lisent mal de la même façon.
- Un petit nombre isolé ou un seul mot manquant échappe plus facilement que les autres erreurs.
- Un très petit défaut dans une figure.
- Les questions sans corrigé officiel : on peut le signaler, mais rien ne prouve que la réponse est juste.

## 9. Licences, et ce qui a été essayé

Ce dépôt ne contient aucun de ces outils ni modèles. Le script les télécharge depuis leurs sources officielles ; ils gardent leur propre licence :

| Outil | Programme | Modèle |
|---|---|---|
| PyMuPDF | AGPL-3.0 (ou licence commerciale) | — |
| Surya | Apache-2.0 | OpenRAIL-M modifiée : gratuit pour la recherche, l’usage personnel et les jeunes entreprises sous 5 millions de dollars de financement ou de revenus ; pas pour concurrencer les services de Datalab |
| LightOnOCR | Apache-2.0 | Apache-2.0 |
| MLX-VLM, mlx-whisper, PyObjC | MIT | modèle Whisper d’origine : MIT |
| llama.cpp | MIT | — |
| Pillow | MIT-CMU | — |
| Apple Vision | fait partie de macOS | — |

État de décembre 2026 ; vérifiez de nouveau avant un usage commercial.

**Essayé** : toutes les étapes sur un Mac avec puce Apple, avec trois pages numérisées inventées, jusqu’aux réponses données dans le site. **Pas essayé** : `install.sh` depuis le début sur un ordinateur neuf ; Linux ; un livre entier avec cette version des programmes. Lancez donc `selftest` pour chaque livre, et tirez toujours les 50 questions.
