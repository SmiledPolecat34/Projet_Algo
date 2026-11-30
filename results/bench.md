<!-- Généré par cmd/benchreport : ne pas modifier à la main. -->

- `goos: linux`
- `goarch: amd64`
- `pkg: Projet_Algo/database`
- `cpu: AMD Ryzen 7 5800X3D 8-Core Processor`

### Insert

Médiane de 5 exécution(s), en ns/row. Entre parenthèses : rapport à la variante la plus rapide pour ce volume. Écart max-min / médiane le plus élevé du groupe : 16 %.

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente log-log |
|---|---:|---:|---:|---:|---:|
| NoIndex | 260.3 ns (×1.0) | 288.4 ns (×1.0) | 279.8 ns (×1.0) | 295.5 ns (×1.0) | 0.02 |
| HashIndex | 468.2 ns (×1.8) | 458.7 ns (×1.6) | 511.1 ns (×1.8) | 919.8 ns (×3.1) | 0.09 |
| SortedIndex | 334.4 ns (×1.3) | 339.9 ns (×1.2) | 380.7 ns (×1.4) | 458.3 ns (×1.6) | 0.05 |
| LinkedListIndex | 308.9 ns (×1.2) | 304.9 ns (×1.1) | 325.8 ns (×1.2) | 389.2 ns (×1.3) | 0.03 |
| HashIndex_v0 | 477.0 ns (×1.8) | 478.6 ns (×1.7) | 529.4 ns (×1.9) | 859.2 ns (×2.9) | 0.08 |

allocs/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| NoIndex | 1011 | 10018 | 100028 | 1000038 |
| HashIndex | 2032 | 20098 | 200559 | 2008239 |
| SortedIndex | 1022 | 10037 | 100057 | 1000077 |
| LinkedListIndex | 2011 | 20018 | 200028 | 2000038 |
| HashIndex_v0 | 2032 | 20098 | 200559 | 2008237 |

### BuildIndex

Médiane de 5 exécution(s), en ns/row. Entre parenthèses : rapport à la variante la plus rapide pour ce volume. Écart max-min / médiane le plus élevé du groupe : 24 %.

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente log-log |
|---|---:|---:|---:|---:|---:|
| HashIndex | 150.2 ns (×5.7) | 154.2 ns (×5.5) | 168.6 ns (×6.0) | 434.1 ns (×11) | 0.14 |
| SortedIndex | 241.0 ns (×9.2) | 317.9 ns (×11) | 433.4 ns (×15) | 554.4 ns (×15) | 0.12 |
| LinkedListIndex | 26.2 ns (×1.0) | 28.0 ns (×1.0) | 28.1 ns (×1.0) | 37.9 ns (×1.0) | 0.05 |

allocs/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| HashIndex | 1023 | 10082 | 100533 | 1008198 |
| SortedIndex | 13 | 21 | 31 | 41 |
| LinkedListIndex | 1002 | 10002 | 100002 | 1000002 |

### SelectUnique

Médiane de 5 exécution(s), en ns/op. Entre parenthèses : rapport à la variante la plus rapide pour ce volume. Écart max-min / médiane le plus élevé du groupe : 14 %.

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente log-log |
|---|---:|---:|---:|---:|---:|
| FullScan | 4.79 µs (×29) | 47.06 µs (×226) | 491.53 µs (×1628) | 9.24 ms (×21832) | 1.09 |
| HashIndex | 166.2 ns (×1.0) | 208.6 ns (×1.0) | 301.9 ns (×1.0) | 423.3 ns (×1.0) | 0.14 |
| SortedIndex | 330.3 ns (×2.0) | 511.5 ns (×2.5) | 831.5 ns (×2.8) | 1.30 µs (×3.1) | 0.20 |
| LinkedListIndex | 5.63 µs (×34) | 55.57 µs (×266) | 568.08 µs (×1882) | 5.79 ms (×13674) | 1.00 |

allocs/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| FullScan | 3 | 3 | 3 | 3 |
| HashIndex | 2 | 2 | 2 | 2 |
| SortedIndex | 3 | 3 | 3 | 3 |
| LinkedListIndex | 3 | 3 | 3 | 3 |

rows/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| FullScan | 1 | 1 | 1 | 1 |
| HashIndex | 1 | 1 | 1 | 1 |
| SortedIndex | 1 | 1 | 1 | 1 |
| LinkedListIndex | 1 | 1 | 1 | 1 |

### SelectGenre

Médiane de 5 exécution(s), en ns/op. Entre parenthèses : rapport à la variante la plus rapide pour ce volume. Écart max-min / médiane le plus élevé du groupe : 35 %.

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente log-log |
|---|---:|---:|---:|---:|---:|
| FullScan | 9.38 µs (×3.6) | 84.84 µs (×3.5) | 1.04 ms (×3.3) | 22.69 ms (×3.9) | 1.12 |
| HashIndex | 2.60 µs (×1.0) | 23.98 µs (×1.0) | 309.57 µs (×1.0) | 5.87 ms (×1.0) | 1.12 |
| SortedIndex | 3.05 µs (×1.2) | 27.32 µs (×1.1) | 332.18 µs (×1.1) | 6.19 ms (×1.1) | 1.10 |
| LinkedListIndex | 10.38 µs (×4.0) | 107.18 µs (×4.5) | 1.30 ms (×4.2) | 15.53 ms (×2.6) | 1.06 |

allocs/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| FullScan | 6 | 9 | 15 | 24 |
| HashIndex | 2 | 2 | 2 | 2 |
| SortedIndex | 3 | 3 | 3 | 3 |
| LinkedListIndex | 6 | 9 | 15 | 24 |

rows/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| FullScan | 51.0 | 500.9 | 5000 | 50014 |
| HashIndex | 51.0 | 500.9 | 5001 | 49995 |
| SortedIndex | 51.0 | 500.9 | 5001 | 49992 |
| LinkedListIndex | 51.0 | 500.9 | 5000 | 50006 |

### SelectRange

Médiane de 5 exécution(s), en ns/op. Entre parenthèses : rapport à la variante la plus rapide pour ce volume. Écart max-min / médiane le plus élevé du groupe : 18 %.

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente log-log |
|---|---:|---:|---:|---:|---:|
| FullScan | 9.30 µs (×23) | 96.43 µs (×76) | 984.33 µs (×112) | 15.43 ms (×91) | 1.07 |
| HashIndex | 9.18 µs (×23) | 96.36 µs (×76) | 1.02 ms (×116) | 16.36 ms (×96) | 1.08 |
| SortedIndex | 396.7 ns (×1.0) | 1.27 µs (×1.0) | 8.75 µs (×1.0) | 170.47 µs (×1.0) | 0.87 |

allocs/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| FullScan | 3 | 3 | 7 | 11 |
| HashIndex | 3 | 3 | 7 | 11 |
| SortedIndex | 3 | 3 | 3 | 3 |

rows/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| FullScan | 2.0 | 10.8 | 100.4 | 999 |
| HashIndex | 2.0 | 10.8 | 100.4 | 999.9 |
| SortedIndex | 2.0 | 10.8 | 100.6 | 1001 |

### OptimHashLookup

Médiane de 5 exécution(s), en ns/op. Entre parenthèses : rapport à la variante la plus rapide pour ce volume. Écart max-min / médiane le plus élevé du groupe : 64 %.

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente log-log |
|---|---:|---:|---:|---:|---:|
| v0_HashKey_copie | 150.8 ns (×4.6) | 909.0 ns (×28) | 6.87 µs (×215) | 63.00 µs (×1944) | 0.87 |
| v1_Value_sans_copie | 33.0 ns (×1.0) | 32.7 ns (×1.0) | 32.0 ns (×1.0) | 32.4 ns (×1.0) | -0.00 |

allocs/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| v0_HashKey_copie | 1 | 1 | 1 | 1 |
| v1_Value_sans_copie | 0 | 0 | 0 | 0 |

### OptimSelectCopy

Médiane de 5 exécution(s), en ns/op. Entre parenthèses : rapport à la variante la plus rapide pour ce volume. Écart max-min / médiane le plus élevé du groupe : 53 %.

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente log-log |
|---|---:|---:|---:|---:|---:|
| v0_copie_par_ligne | 4.01 µs (×1.5) | 39.49 µs (×1.4) | 486.68 µs (×1.3) | 11.21 ms (×1.8) | 1.14 |
| v1_copie_contigue | 2.75 µs (×1.0) | 28.54 µs (×1.0) | 362.08 µs (×1.0) | 6.38 ms (×1.0) | 1.12 |

allocs/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| v0_copie_par_ligne | 51 | 501 | 5002 | 49989 |
| v1_copie_contigue | 2 | 2 | 2 | 2 |

### OptimFullScan

Médiane de 5 exécution(s), en ns/op. Entre parenthèses : rapport à la variante la plus rapide pour ce volume. Écart max-min / médiane le plus élevé du groupe : 10 %.

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente log-log |
|---|---:|---:|---:|---:|---:|
| v0_toHashKey | 6.24 µs (×1.4) | 63.65 µs (×1.3) | 681.05 µs (×1.4) | 11.69 ms (×1.1) | 1.08 |
| v1_egalite_directe | 4.62 µs (×1.0) | 48.98 µs (×1.0) | 485.01 µs (×1.0) | 11.04 ms (×1.0) | 1.11 |

allocs/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| v0_toHashKey | 2 | 2 | 2 | 2 |
| v1_egalite_directe | 3 | 3 | 3 | 3 |

### OptimEndToEnd

Médiane de 5 exécution(s), en ns/op. Entre parenthèses : rapport à la variante la plus rapide pour ce volume. Écart max-min / médiane le plus élevé du groupe : 33 %.

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 | Pente log-log |
|---|---:|---:|---:|---:|---:|
| v0_avant | 4.29 µs (×1.4) | 44.07 µs (×1.5) | 515.92 µs (×1.5) | 11.48 ms (×1.7) | 1.14 |
| v1_apres | 3.17 µs (×1.0) | 30.09 µs (×1.0) | 340.53 µs (×1.0) | 6.89 ms (×1.0) | 1.11 |

allocs/op :

| Variante | n = 1 000 | n = 10 000 | n = 100 000 | n = 1 000 000 |
|---|---:|---:|---:|---:|
| v0_avant | 52 | 502 | 5003 | 49990 |
| v1_apres | 2 | 2 | 2 | 2 |
