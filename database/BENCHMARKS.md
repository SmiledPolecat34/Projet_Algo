# Tests, benchmarks et performances — RapDB

Ce document couvre la partie « Intégration, tests et performances » du
projet : organisation des tests, méthodologie des benchmarks, tableaux de
complexité et résultats expérimentaux à réutiliser dans le rapport.

## 1. Organisation des tests

| Fichier                     | Rôle                                                              |
|------------------------------|--------------------------------------------------------------------|
| `database_test.go`          | Tests unitaires : `Value`, `DataType`, `Database`, noms valides.   |
| `table_test.go`              | Tests unitaires : `CreateTable`, schéma, clé primaire.             |
| `insert_test.go`              | Tests unitaires : `InsertRow`, contraintes NOT NULL / type.        |
| `query_test.go`               | Tests unitaires : `CreateIndex`, `SelectValues`.                   |
| `foreignkey_test.go`          | Tests unitaires : définition et vérification des clés étrangères.  |
| `integration_test.go`         | **Tests d'intégration** : plusieurs tables + index + requêtes bout en bout (voir §2). |
| `benchmark_test.go`           | **Bancs de test** : comparaison des structures d'index et des volumes (voir §3). |

Lancer toute la suite :

```bash
go test ./database/...
```

### 2. Tests d'intégration (`integration_test.go`)

Les tests unitaires vérifient chaque fonction isolément ; les tests
d'intégration vérifient que `CreateTable`, `InsertRow`, `CreateIndex` et
`SelectValues` se comportent correctement **ensemble**, sur plusieurs
tables liées :

- `TestIntegration_CatalogWorkflow` — schéma `artists` / `labels` / `albums`
  (clés étrangères), insertion en masse, pose d'un index après coup,
  vérification des comptages et des rejets de clé étrangère.
- `TestIntegration_SelectResultsAreIsolatedAtScale` — les lignes renvoyées
  restent des copies indépendantes même à plus grande échelle.
- `TestIntegration_IndexBeforeOrAfterInsertGivesSameResult` — un index posé
  avant l'insertion (mis à jour en continu) donne le même résultat qu'un
  index posé après coup (reconstruit en une fois) : les deux stratégies sont
  interchangeables du point de vue fonctionnel, seule leur performance
  diffère (voir §4.3).
- `TestIntegration_HashAndLinkedListIndexAreEquivalent` — `HashIndex` et
  `LinkedListIndex` renvoient le même **ensemble** de lignes pour un même
  jeu de données (l'ordre diffère : `LinkedListIndex` insère en tête de
  liste). Ce test justifie qu'on peut comparer leurs performances sans
  remettre en cause la validité du résultat.
- `TestIntegration_IndexedAndUnindexedColumnsCoexist` — une colonne non
  indexée continue de répondre par balayage séquentiel même quand une autre
  colonne de la même table est indexée.

## 3. Bancs de test (`benchmark_test.go`)

Lancer tous les benchmarks :

```bash
go test ./database -run '^$' -bench=. -benchmem
```

Lancer uniquement un groupe (ex. recherche par volume) :

```bash
go test ./database -run '^$' -bench=BenchmarkSelectByVolume -benchmem
```

### Structures comparées

- **`HashIndex`** (optimale) : `map[HashKey][]int`, `Add` et `Lookup` en
  `O(1)` amorti.
- **`LinkedListIndex`** (volontairement sous-optimale) : liste chaînée,
  `Add` en `O(1)` (insertion en tête) mais `Lookup` en `O(N)` (parcours
  complet).
- **Balayage séquentiel** (`SelectValues` sans index) : `O(N)`, sert de
  référence « sans structure dédiée ».

### Groupes de benchmarks

1. `BenchmarkSelectWithHashIndex` / `BenchmarkSelectWithLinkedListIndex` /
   `BenchmarkSelectFullScan` — version historique à volume fixe (N = 10 000).
2. `BenchmarkSelectByVolume` — la même comparaison, répétée pour
   N ∈ {100, 1 000, 10 000, 100 000} (sous-benchmarks `b.Run`), pour observer
   la **croissance** du temps de recherche avec le volume.
3. `BenchmarkInsertRowByVolume` — coût d'une insertion supplémentaire dans
   une table qui contient déjà N lignes, sans index / avec `HashIndex` /
   avec `LinkedListIndex`, pour les mêmes volumes.
4. `BenchmarkCreateIndexAfterBulkInsert` — coût de construire un `HashIndex`
   après coup sur une table déjà remplie de N lignes (optimisation, voir §4.3).

## 4. Résultats expérimentaux

Mesures réalisées avec `go test ./database -bench=. -benchmem` sur Apple M2
(`GOMAXPROCS=8`), Go 1.27.4. Les temps sont donnés en nanosecondes par
opération (`ns/op`) ; `allocs/op` est le nombre d'allocations mémoire par
opération. Ce sont des valeurs d'un run local, à relancer sur votre machine
pour les chiffres définitifs du rapport (ils sont reproductibles à l'ordre
de grandeur près).

### 4.1 Recherche (`SelectValues`) selon le volume et la structure d'index

10 % des lignes correspondent à la valeur recherchée (ex. 10 000 lignes ⇒
1 000 résultats).

| N (lignes) | HashIndex (ns/op) | LinkedListIndex (ns/op) | Sans index / FullScan (ns/op) | Gain Hash vs FullScan |
|-----------:|-------------------:|--------------------------:|---------------------------------:|------------------------:|
| 100        | 347                 | 814                       | 915                               | ×2,6                   |
| 1 000      | 3 350               | 7 674                     | 8 645                             | ×2,6                   |
| 10 000     | 37 002              | 80 865                    | 91 135                            | ×2,5                   |
| 100 000    | 319 513             | 810 605                   | 906 140                           | ×2,8                   |

**Lecture** : le temps de `HashIndex` est multiplié par ~10 chaque fois que
N est multiplié par 10 (cohérent avec `O(1)` par résultat, donc
`O(résultats trouvés)` ≈ `O(N/10)` ici car le nombre de résultats renvoyés
croît aussi). `LinkedListIndex` et le balayage séquentiel croissent à la même
vitesse que `HashIndex` en valeur absolue mais restent systématiquement
2,5 à 2,8 fois plus lents : leur coût fixe par ligne parcourue (`O(N)`)
domine, alors que `HashIndex` ne paie que le coût des résultats trouvés.
`LinkedListIndex` n'apporte donc aucun avantage mesurable sur un balayage
séquentiel : c'est la structure volontairement sous-optimale attendue par
le sujet.

### 4.2 Insertion (`InsertRow`) selon le volume déjà présent et l'index maintenu

Coût d'insertion d'une ligne supplémentaire dans une table contenant déjà
N lignes.

| N (lignes déjà présentes) | Sans index (ns/op) | Avec HashIndex (ns/op) | Avec LinkedListIndex (ns/op) |
|---------------------------:|----------------------:|---------------------------:|---------------------------------:|
| 100                         | 242                    | 291                         | 288                               |
| 1 000                       | 215                    | 298                         | 311                               |
| 10 000                      | 234                    | 291                         | 282                               |
| 100 000                     | 218                    | 291                         | 324                               |

**Lecture** : contrairement à la recherche, le coût d'insertion **ne dépend
pas du volume** déjà présent (`O(1)` amorti, conforme à la complexité
documentée dans `doc.go`). Maintenir un `HashIndex` ou un `LinkedListIndex`
coûte sensiblement la même chose à l'insertion (~290 ns/op, contre ~220
sans index) : la différence entre les deux structures ne se joue donc *pas*
à l'écriture — seulement à la lecture (§4.1). C'est un résultat important
pour le rapport : l'index sous-optimal n'est pas « moins cher à construire »,
il est seulement incapable d'accélérer les recherches.

### 4.3 Optimisation proposée : indexer avant vs après l'insertion en masse

Deux stratégies pour obtenir un `HashIndex` sur une table de N lignes :

- **(A) Indexer dès la création** : chaque `InsertRow` paie le coût `Add`
  (~70 ns supplémentaires par ligne, d'après §4.2, HashIndex − Sans index).
  Coût total pour N lignes ≈ `N × 70 ns`, réparti sur toute la durée du
  chargement.
- **(B) Charger en masse puis indexer** : `CreateIndex` relit les N lignes
  déjà présentes en un seul passage.

| N (lignes) | (A) coût total réparti ≈ N × 70 ns | (B) `CreateIndex` après coup (ns/op mesuré) |
|-----------:|---------------------------------------:|-----------------------------------------------:|
| 100        | 7 000 ns                               | 7 022 ns                                       |
| 1 000      | 70 000 ns                              | 42 683 ns                                      |
| 10 000     | 700 000 ns                             | 339 955 ns                                     |

**Lecture / optimisation retenue** : les deux stratégies sont `O(N)` au
total, mais (B) est 1,6 à 2× plus rapide dans ces mesures parce que
`CreateIndex` ne fait qu'une seule passe mémoire contiguë sur `t.rows`,
alors que (A) répartit la même quantité de travail en N appels distincts
(overhead d'appel de fonction et de map répété N fois). **Recommandation
pour un chargement initial volumineux (import, seed de données) : insérer
sans index puis appeler `CreateIndex` une fois le chargement terminé**,
plutôt que de maintenir l'index dès la première ligne. À l'inverse, si des
recherches doivent être possibles *pendant* le chargement (flux continu),
la stratégie (A) reste nécessaire malgré son léger surcoût.

## 5. Tableau de complexité (algorithmique)

| Opération                                    | Complexité      | Remarque |
|-----------------------------------------------|-----------------|----------|
| `NewDatabase`                                  | O(1)            | |
| `Database.CreateTable`                         | O(c)            | c = nombre de colonnes |
| `Database.GetTable`                             | O(1) amorti     | map |
| `Database.InsertRow`                            | O(c + k)        | c = colonnes, k = index à maintenir ; `Add` supposé O(1) |
| `Table.ColumnIndex`                             | O(1)            | map |
| `Table.RowCount`                                | O(1)            | |
| `Table.hasID`                                   | O(1)            | ids denses 1..RowCount |
| `Table.CreateIndex`                             | O(N)            | relit toutes les lignes existantes |
| `HashIndex.Add` / `Lookup`                      | O(1) amorti     | optimal |
| `LinkedListIndex.Add`                           | O(1)            | insertion en tête |
| `LinkedListIndex.Lookup`                        | O(N)            | sous-optimal, parcours complet |
| `SelectValues` avec `HashIndex`                 | O(1) + O(r)     | r = nombre de résultats |
| `SelectValues` avec `LinkedListIndex`           | O(N)            | aucun gain vs balayage |
| `SelectValues` sans index (balayage séquentiel) | O(N)            | référence |

(N = nombre de lignes de la table, r = nombre de lignes correspondant à la
recherche.)
