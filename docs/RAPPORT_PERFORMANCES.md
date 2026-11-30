# RapDB — Intégration, tests et performances

Partie 3 du projet : suite de tests, banc de test des structures de données,
mesures, optimisations et justification des choix techniques.

Les chiffres de ce document proviennent de `results/bench.md` (généré
automatiquement à partir de `results/bench_raw.txt`). Toutes les mesures sont
la **médiane de 5 exécutions**.

**Machine :** AMD Ryzen 7 5800X3D (96 Mo de cache L3), 16 Go de RAM, Linux
WSL2, Go 1.27.4. Les valeurs absolues dépendent de la machine ; ce sont les
**rapports** entre structures et l'**évolution avec n** qui comptent.

---

## 1. Ce qui a été ajouté

| Fichier | Rôle |
|---|---|
| `database/sorted_index.go` | `SortedIndex` : 3ᵉ structure (tableau trié + dichotomie), recherche par intervalle |
| `database/index.go` | `HashIndex` optimisé (clé `Value` directe, `Lookup` sans copie) |
| `database/query.go` | `SelectValues` corrigé (normalisation) et optimisé (copie contiguë), nouveau `SelectRange` |
| `database/index_test.go` | tests de contrat exécutés sur **tous** les index |
| `database/select_test.go` | tests de `SelectValues` / `SelectRange` pour chaque stratégie |
| `database/integration_test.go` | tests d'intégration de bout en bout |
| `database/baseline_test.go` | version d'origine (avant optimisation), pour les comparaisons |
| `database/bench_suite_test.go` | banc de test (1 000 → 1 000 000 lignes) |
| `cmd/benchreport/` | conversion des résultats bruts en CSV + tableaux Markdown |
| `scripts/bench.sh` | lancement reproductible de toute la chaîne |
| `results/` | résultats bruts, CSV, tableaux, configuration de la machine |

---

## 2. Tests

### 2.1 Organisation

- **Tests unitaires** (`index_test.go`, `select_test.go`) — le même jeu de
  tests est exécuté sur chaque implémentation de l'interface `Index`
  (`HashIndex`, `SortedIndex`, `LinkedListIndex` et l'ancienne version de
  `HashIndex`) et sur chaque stratégie de recherche (sans index + chaque index).
  Cas couverts : index vide, doublons, valeur absente, `NULL` (regroupés et
  distincts de 0), `INT` 1 ≠ `STRING` "1", ajouts après une recherche,
  intervalles (bornes incluses, vides, inversées, hors domaine), erreurs
  (colonne/table inconnue, index nil, bornes invalides), indépendance des
  lignes renvoyées (modification et `append`), index incohérent (rowID hors
  limites).
- **Tests d'intégration** (`integration_test.go`) :
  - scénario complet artistes → labels → albums (celui de `doc.go`), avec
    index créé **avant** et **après** les insertions, insertions refusées
    (clé étrangère, `NOT NULL`, type) qui ne doivent toucher ni la table ni les
    index, recherche par égalité, par intervalle et sur `NULL` ;
  - **test d'équivalence** : 3 000 albums pseudo-aléatoires (graine fixe), dont
    ~10 % d'insertions invalides. Pour chaque colonne, chaque valeur présente
    (+ valeurs absentes + `NULL`) et chaque type d'index, le résultat doit être
    identique à celui du parcours complet (oracle). 50 recherches par intervalle
    sont vérifiées de la même façon ;
  - l'ancienne et la nouvelle version de `SelectValues` donnent les mêmes
    résultats (l'optimisation ne change pas le comportement).
- **Tests existants** des autres parties (tables, insertion, clés
  étrangères) : conservés, ils passent toujours.

### 2.2 Résultats

```
go test ./... -cover
ok   Projet_Algo/database   coverage: 99.5% of statements
```

114 tests et sous-tests, 0 échec. Toutes les données aléatoires utilisent une
graine fixe : les tests sont déterministes.

### 2.3 Bug trouvé par les tests

`SelectValues` ne normalisait pas la valeur recherchée, contrairement à ce que
demande `doc.go`. Une valeur égale mais construite à la main, par exemple
`Value{Type: TypeInt, Int: 20, Str: "x"}`, n'était **jamais trouvée** (ni par
l'index, ni par le parcours). Corrigé ; le test
`TestBaselineSelectValuesMissedNonNormalizedValue` montre l'ancien
comportement et vérifie la correction.

---

## 3. Complexités théoriques

n = nombre de lignes, r = nombre de lignes renvoyées, c = nombre de colonnes.

| Structure | Insertion (`Add`) | Égalité (`Lookup`) | Intervalle | Construction sur n lignes | Mémoire |
|---|---|---|---|---|---|
| Aucun index (parcours) | — | O(n) | O(n) | — | 0 |
| `HashIndex` | O(1) amorti | **O(1)** en moyenne | ✗ (parcours O(n)) | O(n) | O(n), une slice par valeur distincte |
| `SortedIndex` | O(1) amorti (tri différé) | **O(log n + r)** (+ O(n log n) une fois après des ajouts désordonnés) | **O(log n + r)** | O(n log n) | O(n), contiguë |
| `LinkedListIndex` (sous-optimal) | O(1) | O(n) | ✗ | O(n) | O(n), un nœud alloué par ligne |

À chaque recherche il faut ajouter **O(r·c)** pour copier les lignes renvoyées
(`SelectValues` renvoie des copies).

Opérations du moteur (parties 1 et 2) :

| Opération | Complexité |
|---|---|
| `CreateTable` | O(c) |
| `GetTable`, `ColumnIndex`, `RowCount` | O(1) |
| `InsertRow` (avec k index) | O(c + k) amorti |
| Vérification de clé étrangère (`hasID`) | O(1) |

---

## 4. Résultats expérimentaux

La **pente log-log** est la pente de la droite log(temps) = f(log n) : ≈ 0
pour un coût constant, ≈ 1 pour un coût linéaire. Elle permet de vérifier
expérimentalement la complexité.

### 4.1 Recherche par égalité sur une clé unique (1 ligne renvoyée)

| Structure | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente |
|---|---:|---:|---:|---:|---:|
| Parcours complet | 4,79 µs | 47,06 µs | 491,5 µs | 9,24 ms | 1,09 |
| **HashIndex** | **166 ns** | **209 ns** | **302 ns** | **423 ns** | **0,14** |
| SortedIndex | 330 ns | 512 ns | 832 ns | 1,30 µs | 0,20 |
| LinkedListIndex | 5,63 µs | 55,57 µs | 568,1 µs | 5,79 ms | 1,00 |

- Les pentes confirment la théorie : ≈ 1 pour le parcours et la liste chaînée
  (O(n)), proche de 0 pour le hachage (O(1)), faible pour l'index trié
  (O(log n)).
- À 1 million de lignes, `HashIndex` est **~21 800 fois** plus rapide que le
  parcours complet.
- Le hachage n'est pas parfaitement constant (166 → 423 ns) : au-delà de
  100 000 lignes, les données ne tiennent plus dans le cache du processeur et
  chaque accès coûte un défaut de cache. Même effet sur `SortedIndex`
  (log₂ n double entre 10³ et 10⁶ mais le temps est ×4).
- `LinkedListIndex` est aussi lent qu'un parcours sans index : il ne sert à
  rien. À 1 M lignes il bat même le parcours, car un nœud contient la valeur
  directement alors que le parcours suit deux pointeurs (slice de lignes →
  ligne).

### 4.2 Recherche par intervalle (~0,1 % des lignes)

| Structure | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente |
|---|---:|---:|---:|---:|---:|
| Parcours complet | 9,30 µs | 96,43 µs | 984,3 µs | 15,43 ms | 1,07 |
| HashIndex (inutilisable → parcours) | 9,18 µs | 96,36 µs | 1,02 ms | 16,36 ms | 1,08 |
| **SortedIndex** | **397 ns** | **1,27 µs** | **8,75 µs** | **170,5 µs** | 0,87 |

- `HashIndex` ne sait pas répondre à un intervalle : même coût qu'un parcours.
- `SortedIndex` est **23 à 112 fois** plus rapide que le parcours. Sa pente (0,87) n'est pas
  proche de 0 parce que le nombre de lignes renvoyées grandit avec n
  (r = 0,1 % de n) : le coût O(r) de la copie domine, pas la dichotomie.

### 4.3 Recherche peu sélective (5 % des lignes renvoyées)

| Structure | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente |
|---|---:|---:|---:|---:|---:|
| Parcours complet | 9,38 µs | 84,84 µs | 1,04 ms | 22,69 ms | 1,12 |
| **HashIndex** | **2,60 µs** | **23,98 µs** | **309,6 µs** | **5,87 ms** | 1,12 |
| SortedIndex | 3,05 µs | 27,32 µs | 332,2 µs | 6,19 ms | 1,10 |
| LinkedListIndex | 10,38 µs | 107,2 µs | 1,30 ms | 15,53 ms | 1,06 |

Toutes les pentes valent ≈ 1, **même avec un index** : quand la requête
renvoie une fraction fixe de la table, c'est la copie des r = n/20 lignes qui
coûte, pas la recherche. Le gain d'un index tombe à ×3,5 seulement.
→ Un index est surtout rentable sur des colonnes **sélectives**.

### 4.4 Coût à l'insertion (index sur `title`, coût moyen par ligne)

| Structure | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| Aucun index | 260 ns | 288 ns | 280 ns | 296 ns |
| HashIndex | 468 ns (×1,8) | 459 ns (×1,6) | 511 ns (×1,8) | 920 ns (×3,1) |
| SortedIndex | 334 ns (×1,3) | 340 ns (×1,2) | 381 ns (×1,4) | 458 ns (×1,6) |
| LinkedListIndex | 309 ns (×1,2) | 305 ns (×1,1) | 326 ns (×1,2) | 389 ns (×1,3) |

Construction d'un index sur une table déjà remplie (`CreateIndex` + 1ʳᵉ
recherche, donc **tri compris** pour `SortedIndex`), par ligne :

| Structure | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| HashIndex | 150 ns | 154 ns | 169 ns | 434 ns |
| SortedIndex | 241 ns | 318 ns | 433 ns | 554 ns |
| LinkedListIndex | 26 ns | 28 ns | 28 ns | 38 ns |

- Un index n'est pas gratuit : `HashIndex` **double** le coût d'une insertion
  (×3 à 1 M lignes, à cause des agrandissements de la table de hachage et des
  défauts de cache).
- Le coût par ligne de `SortedIndex` augmente lentement avec n : c'est le
  terme log n du tri O(n log n).
- `SortedIndex` alloue très peu (41 allocations pour 1 M lignes, contre
  ~1 M pour `HashIndex` et la liste chaînée) : un seul tableau contigu.

---

## 5. Optimisations proposées et mesurées

Chaque optimisation est comparée à la version d'origine
(`database/baseline_test.go`) sur les mêmes données. Recherche sur `genre`
(5 % des lignes).

| Optimisation | Mesure | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---|---:|---:|---:|---:|
| **O1** `HashIndex.Lookup` sans copie + clé `Value` directe | `Lookup` seul | 151 → 33 ns (**×4,6**) | 909 → 33 ns (**×28**) | 6,87 µs → 32 ns (**×215**) | 63 µs → 32 ns (**×1 944**) |
| **O2** Copie des lignes dans un seul bloc mémoire | `SelectValues` | 4,01 → 2,75 µs (×1,5) | 39,5 → 28,5 µs (×1,4) | 487 → 362 µs (×1,3) | 11,2 → 6,4 ms (**×1,8**) |
| **O3** Parcours par `==` au lieu de `toHashKey` | parcours complet | 6,24 → 4,62 µs (×1,4) | 63,7 → 49,0 µs (×1,3) | 681 → 485 µs (×1,4) | 11,7 → 11,0 ms (×1,1) |
| **Total** (index + recherche) | `SelectValues` | 4,29 → 3,17 µs (×1,4) | 44,1 → 30,1 µs (×1,5) | 516 → 341 µs (×1,5) | 11,5 → 6,9 ms (**×1,7**) |

Allocations par recherche (5 % des lignes) :

| | n = 1 000 | n = 1 000 000 |
|---|---:|---:|
| Avant | 52 | 49 990 |
| Après | **2** | **2** |

- **O1** : l'ancien `Lookup` recopiait la liste des rowID (O(r)) ; le nouveau
  est réellement en O(1) (pente 0,00 contre 0,87). Contrepartie documentée : la
  slice renvoyée est en lecture seule.
- **O2** : une allocation par ligne renvoyée devient 2 allocations au total,
  ce qui soulage le ramasse-miettes. Les lignes restent indépendantes (slice à
  capacité bornée, vérifié par un test).
- **O3** : gain modeste ; à 1 M lignes le temps est dominé par les accès
  mémoire, pas par la comparaison.
- **Sans effet mesurable** : O1 ne change pas le coût d'insertion
  (`HashIndex` vs `HashIndex_v0` : écart dans le bruit de mesure).

### Pistes non implémentées

- **B-tree** à la place de `SortedIndex` : insertion et recherche en
  O(log n) garanties, sans le cas défavorable « une insertion désordonnée /
  une recherche » qui oblige `SortedIndex` à retrier.
- **Renvoyer des rowID ou un itérateur** au lieu de copier les lignes : c'est
  la copie qui domine les recherches peu sélectives (§ 4.3).
- **Préallouer** la table et l'index quand le nombre de lignes à charger est
  connu (supprime les agrandissements successifs, sensibles à 1 M lignes).

---

## 6. Choix techniques justifiés par les mesures

| Besoin | Choix | Justification |
|---|---|---|
| Égalité sur une colonne sélective (clé, identifiant, clé étrangère, nom) | `HashIndex` | O(1) mesuré (pente 0,14), ×21 800 contre le parcours à 1 M lignes |
| Intervalles (années, durées) ou besoin d'ordre | `SortedIndex` | seul à accélérer les intervalles (×23 à ×112) ; égalité ~3× plus lente que le hachage mais toujours O(log n) |
| Colonne peu sélective (quelques valeurs distinctes) | pas d'index, ou index seulement si la colonne est très lue | gain ×3,5 seulement, pour une insertion ×1,6 à ×1,8 plus chère |
| — | `LinkedListIndex` **rejeté** | O(n) comme le parcours, sans aucun gain ; conservé comme point de comparaison |
| Table peu lue, beaucoup écrite | pas d'index | chaque index ralentit toutes les insertions |

---

## 7. Lancer les tests

Depuis la racine du projet (si `go` n'est pas reconnu : `source ~/.zshrc`).

| Commande | Effet |
|---|---|
| `go test ./... -cover` | tous les tests + taux de couverture |
| `go test ./... -cover -count=1` | idem, en forçant une vraie exécution (sans le cache, qui affiche `(cached)`) |
| `go test ./database -v -count=1` | détail de chaque test (`--- PASS` / `--- FAIL`) |
| `go test ./database -run Integration -v -count=1` | uniquement les tests d'intégration |
| `go test ./database -run TestIndexContract -v -count=1` | uniquement les tests des 3 index |
| `go test ./database -run TestSelectRange -v -count=1` | uniquement les recherches par intervalle |
| `go clean -testcache` | vide le cache des tests |

`-run` accepte une expression régulière sur le nom des tests, `-v` affiche le
détail, `-count=1` désactive le cache.

Mini benchmark pour une démonstration (~20 s) :

```bash
RAPDB_BENCH_SIZES=1000,10000 go test ./database -run '^$' -bench 'SelectUnique' -benchtime=200ms
```

Le dossier `results/` contient les résultats du benchmark complet utilisés
dans ce rapport : ne pas le supprimer (le régénérer prend ~17 min).

---

## 8. Reproduire les mesures

```bash
go test ./... -cover        # tests
scripts/bench.sh            # banc de test complet (~17 min, ~3 Go de RAM)
```

Variables : `COUNT` (répétitions, défaut 5), `BENCHTIME` (défaut 1s),
`RAPDB_BENCH_SIZES` (défaut `1000,10000,100000,1000000`), `BENCH` (filtre),
`OUT` (dossier de sortie, défaut `results`). Essai rapide :

```bash
COUNT=2 BENCHTIME=200ms RAPDB_BENCH_SIZES=1000,10000 OUT=/tmp/bench scripts/bench.sh
```

Le script lance d'abord les tests (aucune mesure si un test échoue), enregistre
la machine et les paramètres dans `env.txt`, puis produit `bench_raw.txt`,
`bench.csv` (médiane, min, max par mesure) et `bench.md` (tableaux).

**Ce qui rend les mesures reproductibles :** données pseudo-aléatoires à graine
fixe ; clés recherchées tirées parmi 1 024 valeurs différentes (pas toujours la
même, sinon tout reste en cache) ; données générées hors chronométrage ;
médiane de 5 répétitions.

**Limites :** les mesures ont été faites sous WSL2, sur une machine non
isolée. La dispersion (max − min) / médiane reste sous 25 % pour l'insertion,
la construction d'index, la recherche sur clé unique et par intervalle, mais
atteint 33 à 64 % pour les groupes qui allouent beaucoup (recherche peu
sélective et comparaisons avant / après : effet du ramasse-miettes). Ces écarts ne changent aucun classement ni
aucune conclusion.
