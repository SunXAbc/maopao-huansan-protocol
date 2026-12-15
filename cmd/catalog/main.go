// Rebuild the embedded reference data from the user's original desktop source.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		panic("go run ./cmd/catalog <path to original src>")
	}
	read := func(name string) string {
		b, e := os.ReadFile(filepath.Join(os.Args[1], name))
		if e != nil {
			panic(e)
		}
		return strings.TrimPrefix(string(b), "\ufeff")
	}
	rows := func(name, keys string) []map[string]any {
		var result []map[string]any
		fields := strings.Fields(keys)
		for i, s := range strings.Split(read(name), "\n") {
			s = strings.TrimSpace(s)
			if !strings.HasPrefix(s, "{") {
				continue
			}
			s = strings.TrimSuffix(s, ",")
			s = regexp.MustCompile("UpgradeKind::([a-zA-Z]+)").ReplaceAllString(s, "\"$1\"")
			s = strings.NewReplacer("L\"", "\"", "{", "[", "}", "]").Replace(s)
			var row []any
			if err := json.Unmarshal([]byte(s), &row); err != nil || len(row) > len(fields) {
				panic(fmt.Sprintf("%s %d %v", name, i+1, err))
			}
			record := map[string]any{}
			for j, v := range row {
				record[fields[j]] = v
			}
			result = append(result, record)
		}
		return result
	}
	keys := "Kind Map Target Name Count Light Answers AnswerCount Required Max Force Alternatives Slot Row HeroSkill PartnerSkill HP"
	steps := append(rows("UpgradePlanData.inc", keys), rows("UpgradePlanAfter10.inc", keys)...)
	quiz := []map[string]string{}
	for _, pair := range regexp.MustCompile("\\{L\"([^\"]+)\",\\s*L\"([^\"]+)\"\\}").FindAllStringSubmatch(read("UpgradeQuiz.h"), -1) {
		quiz = append(quiz, map[string]string{"Question": pair[1], "Answer": pair[2]})
	}
	tables := map[string]any{"Steps": steps, "Maps": rows("MapCatalogData.inc", "ID Name"), "Grind": rows("GrindRoutesData.inc", "Level Map Target Match Place Name"), "Rings": rows("RingRoutes.inc", "Name Flow Map Target Limit Tier MP"), "Quiz": quiz}
	for name, want := range map[string]int{"Steps": 641, "Maps": 906, "Grind": 56, "Rings": 92} {
		n := len(tables[name].([]map[string]any))
		fmt.Println(name, n)
		if n != want {
			panic("unexpected row count")
		}
	}
	fmt.Println("Quiz", len(quiz))
	raw, err := json.Marshal(tables)
	if err != nil {
		panic(err)
	}
	if err = os.WriteFile("data/catalog.json", raw, 0644); err != nil {
		panic(err)
	}
}
