#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

COUNT="${COUNT:-5}"
BENCHTIME="${BENCHTIME:-1s}"
BENCH="${BENCH:-^Benchmark(Insert|BuildIndex|SelectUnique|SelectGenre|SelectRange|Optim)}"
OUT="${OUT:-results}"
export RAPDB_BENCH_SIZES="${RAPDB_BENCH_SIZES:-1000,10000,100000,1000000}"

mkdir -p "$OUT"

go vet ./...
go test ./... -count=1

{
  echo "date        : $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "commit      : $(git rev-parse --short HEAD 2>/dev/null || echo inconnu)$(git diff --quiet 2>/dev/null || echo ' (modifications locales)')"
  echo "go          : $(go version)"
  echo "machine     : $(uname -srm)"
  echo "cpu         : $(grep -m1 'model name' /proc/cpuinfo 2>/dev/null | cut -d: -f2- | sed 's/^ *//' || echo inconnu)"
  echo "count       : $COUNT"
  echo "benchtime   : $BENCHTIME"
  echo "bench       : $BENCH"
  echo "sizes       : $RAPDB_BENCH_SIZES"
} > "$OUT/env.txt"
cat "$OUT/env.txt"

go test ./database -run '^$' -bench "$BENCH" -benchmem \
  -count "$COUNT" -benchtime "$BENCHTIME" -timeout 0 | tee "$OUT/bench_raw.txt"

go run ./cmd/benchreport -csv "$OUT/bench.csv" -md "$OUT/bench.md" < "$OUT/bench_raw.txt"
echo
echo "Résultats : $OUT/bench.md, $OUT/bench.csv, $OUT/bench_raw.txt"
