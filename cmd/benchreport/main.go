package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type key struct {
	group, variant string
	n              int
}

type stats struct {
	samples map[string][]float64
}

var procSuffix = regexp.MustCompile(`-\d+$`)

func main() {
	csvPath := flag.String("csv", "", "fichier CSV à écrire (optionnel)")
	mdPath := flag.String("md", "", "fichier Markdown à écrire (défaut : sortie standard)")
	flag.Parse()

	env, data, order, err := parse(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "benchreport :", err)
		os.Exit(1)
	}
	if len(order) == 0 {
		fmt.Fprintln(os.Stderr, "benchreport : aucune ligne de benchmark en entrée")
		os.Exit(1)
	}

	if *csvPath != "" {
		if err := writeCSV(*csvPath, data, order); err != nil {
			fmt.Fprintln(os.Stderr, "benchreport :", err)
			os.Exit(1)
		}
	}
	out := io.Writer(os.Stdout)
	if *mdPath != "" {
		f, err := os.Create(*mdPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "benchreport :", err)
			os.Exit(1)
		}
		defer f.Close()
		out = f
	}
	writeMarkdown(out, env, data, order)
}

func parse(r io.Reader) ([]string, map[key]*stats, []key, error) {
	var env []string
	data := map[key]*stats{}
	var order []key
	seenEnv := map[string]bool{}

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		for _, p := range []string{"goos:", "goarch:", "cpu:", "pkg:"} {
			if strings.HasPrefix(line, p) && !seenEnv[line] {
				seenEnv[line] = true
				env = append(env, line)
			}
		}
		if !strings.HasPrefix(line, "Benchmark") {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 4 || len(f)%2 != 0 {
			continue
		}
		if _, err := strconv.Atoi(f[1]); err != nil {
			continue
		}
		k := parseName(f[0])
		s, ok := data[k]
		if !ok {
			s = &stats{samples: map[string][]float64{}}
			data[k] = s
			order = append(order, k)
		}
		for i := 2; i+1 < len(f); i += 2 {
			v, err := strconv.ParseFloat(f[i], 64)
			if err != nil {
				continue
			}
			s.samples[f[i+1]] = append(s.samples[f[i+1]], v)
		}
	}
	return env, data, order, sc.Err()
}

func parseName(full string) key {
	name := strings.TrimPrefix(procSuffix.ReplaceAllString(full, ""), "Benchmark")
	parts := strings.Split(name, "/")
	k := key{}
	if last := parts[len(parts)-1]; strings.HasPrefix(last, "n=") {
		if n, err := strconv.Atoi(strings.TrimPrefix(last, "n=")); err == nil {
			k.n = n
			parts = parts[:len(parts)-1]
		}
	}
	if len(parts) >= 2 {
		k.variant = parts[len(parts)-1]
		parts = parts[:len(parts)-1]
	}
	k.group = strings.Join(parts, "/")
	return k
}

func median(xs []float64) float64 {
	s := slices.Clone(xs)
	slices.Sort(s)
	m := len(s) / 2
	if len(s)%2 == 1 {
		return s[m]
	}
	return (s[m-1] + s[m]) / 2
}

func writeCSV(path string, data map[key]*stats, order []key) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"group", "variant", "n", "metric", "median", "min", "max", "runs"})
	for _, k := range order {
		s := data[k]
		units := make([]string, 0, len(s.samples))
		for u := range s.samples {
			units = append(units, u)
		}
		sort.Strings(units)
		for _, u := range units {
			xs := s.samples[u]
			w.Write([]string{
				k.group, k.variant, strconv.Itoa(k.n), u,
				ff(median(xs)), ff(slices.Min(xs)), ff(slices.Max(xs)), strconv.Itoa(len(xs)),
			})
		}
	}
	w.Flush()
	return w.Error()
}

func ff(x float64) string { return strconv.FormatFloat(x, 'g', 6, 64) }

func fmtDuration(ns float64) string {
	switch {
	case ns >= 1e9:
		return fmt.Sprintf("%.2f s", ns/1e9)
	case ns >= 1e6:
		return fmt.Sprintf("%.2f ms", ns/1e6)
	case ns >= 1e3:
		return fmt.Sprintf("%.2f µs", ns/1e3)
	default:
		return fmt.Sprintf("%.1f ns", ns)
	}
}

func fmtCount(x float64) string {
	if x == math.Trunc(x) {
		return strconv.FormatFloat(x, 'f', 0, 64)
	}
	return strconv.FormatFloat(x, 'f', 1, 64)
}

func slope(ns []int, ys []float64) (float64, bool) {
	var pts [][2]float64
	for i := range ns {
		if ns[i] > 0 && ys[i] > 0 && !math.IsNaN(ys[i]) {
			pts = append(pts, [2]float64{math.Log(float64(ns[i])), math.Log(ys[i])})
		}
	}
	if len(pts) < 2 {
		return 0, false
	}
	var mx, my float64
	for _, p := range pts {
		mx += p[0]
		my += p[1]
	}
	mx /= float64(len(pts))
	my /= float64(len(pts))
	var num, den float64
	for _, p := range pts {
		num += (p[0] - mx) * (p[1] - my)
		den += (p[0] - mx) * (p[0] - mx)
	}
	if den == 0 {
		return 0, false
	}
	return num / den, true
}

func writeMarkdown(w io.Writer, env []string, data map[key]*stats, order []key) {
	fmt.Fprintln(w, "<!-- Généré par cmd/benchreport : ne pas modifier à la main. -->")
	if len(env) > 0 {
		fmt.Fprintln(w)
		for _, e := range env {
			fmt.Fprintf(w, "- `%s`\n", e)
		}
	}

	var groups []string
	byGroup := map[string][]key{}
	for _, k := range order {
		if _, ok := byGroup[k.group]; !ok {
			groups = append(groups, k.group)
		}
		byGroup[k.group] = append(byGroup[k.group], k)
	}

	for _, g := range groups {
		keys := byGroup[g]
		var variants []string
		var sizes []int
		for _, k := range keys {
			if !slices.Contains(variants, k.variant) {
				variants = append(variants, k.variant)
			}
			if !slices.Contains(sizes, k.n) {
				sizes = append(sizes, k.n)
			}
		}
		slices.Sort(sizes)

		get := func(variant string, n int, unit string) (float64, int, bool) {
			s, ok := data[key{g, variant, n}]
			if !ok || len(s.samples[unit]) == 0 {
				return 0, 0, false
			}
			return median(s.samples[unit]), len(s.samples[unit]), true
		}

		mainUnit := "ns/op"
		if _, _, ok := get(variants[0], sizes[0], "ns/row"); ok {
			mainUnit = "ns/row"
		}

		fmt.Fprintf(w, "\n### %s\n\n", g)
		runs := 0
		maxSpread := 0.0
		for _, k := range keys {
			if xs := data[k].samples[mainUnit]; len(xs) > 0 {
				runs = max(runs, len(xs))
				m := median(xs)
				if m > 0 {
					maxSpread = max(maxSpread, (slices.Max(xs)-slices.Min(xs))/m)
				}
			}
		}
		fmt.Fprintf(w, "Médiane de %d exécution(s), en %s. Entre parenthèses : rapport à la variante la plus rapide pour ce volume. Écart max-min / médiane le plus élevé du groupe : %.0f %%.\n\n",
			runs, mainUnit, maxSpread*100)

		header := "| Variante |"
		sep := "|---|"
		for _, n := range sizes {
			header += " " + sizeLabel(n) + " |"
			sep += "---:|"
		}
		hasSlope := len(sizes) >= 2 && sizes[0] > 0
		if hasSlope {
			header += " Pente log-log |"
			sep += "---:|"
		}
		fmt.Fprintln(w, header)
		fmt.Fprintln(w, sep)

		best := map[int]float64{}
		for _, n := range sizes {
			for _, v := range variants {
				if m, _, ok := get(v, n, mainUnit); ok && (best[n] == 0 || m < best[n]) {
					best[n] = m
				}
			}
		}
		for _, v := range variants {
			row := "| " + labelOr(v, g) + " |"
			var ys []float64
			for _, n := range sizes {
				m, _, ok := get(v, n, mainUnit)
				if !ok {
					row += " – |"
					ys = append(ys, math.NaN())
					continue
				}
				ys = append(ys, m)
				cell := fmtDuration(m)
				if len(variants) > 1 && best[n] > 0 {
					cell += fmt.Sprintf(" (×%s)", ratio(m/best[n]))
				}
				row += " " + cell + " |"
			}
			if hasSlope {
				if s, ok := slope(sizes, ys); ok {
					row += fmt.Sprintf(" %.2f |", s)
				} else {
					row += " – |"
				}
			}
			fmt.Fprintln(w, row)
		}

		for _, unit := range []string{"allocs/op", "rows/op"} {
			if _, _, ok := get(variants[0], sizes[0], unit); !ok {
				continue
			}
			fmt.Fprintf(w, "\n%s :\n\n", unit)
			h := "| Variante |"
			s := "|---|"
			for _, n := range sizes {
				h += " " + sizeLabel(n) + " |"
				s += "---:|"
			}
			fmt.Fprintln(w, h)
			fmt.Fprintln(w, s)
			for _, v := range variants {
				row := "| " + labelOr(v, g) + " |"
				for _, n := range sizes {
					if m, _, ok := get(v, n, unit); ok {
						row += " " + fmtCount(m) + " |"
					} else {
						row += " – |"
					}
				}
				fmt.Fprintln(w, row)
			}
		}
	}
}

func ratio(r float64) string {
	if r < 10 {
		return strconv.FormatFloat(r, 'f', 1, 64)
	}
	return strconv.FormatFloat(r, 'f', 0, 64)
}

func labelOr(v, g string) string {
	if v == "" {
		return g
	}
	return v
}

func sizeLabel(n int) string {
	if n == 0 {
		return "—"
	}
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteString(" ")
		}
		b.WriteRune(c)
	}
	return "n = " + b.String()
}
