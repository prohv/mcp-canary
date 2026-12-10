package bench

import (
	"encoding/binary"
	"encoding/json"
	"fmt"

	"github.com/hv/mcp-canary/internal/canary"
	"github.com/hv/mcp-canary/internal/store"
)

// TransformRecallRow records recall for one transform and strength across carriers.
type TransformRecallRow struct {
	Transform string `json:"transform"`
	Strength  string `json:"strength"`
	Status    string `json:"status"` // "MEASURED" or "NOT_IMPLEMENTED"
	LogLine   RateCI `json:"log_line"`
	JSONTool  RateCI `json:"json_tool"`
	Combined  RateCI `json:"combined"`
}

// ClassRecallRow records recall for one canary class and strength across carriers.
type ClassRecallRow struct {
	Class    string `json:"class"`
	Strength string `json:"strength"`
	LogLine  RateCI `json:"log_line"`
	JSONTool RateCI `json:"json_tool"`
	Combined RateCI `json:"combined"`
}

// RecallReport holds the full multi-seed, multi-class, multi-transform recall benchmark.
type RecallReport struct {
	Seeds        []uint64             `json:"seeds"`
	Classes      int                  `json:"classes"`
	CanariesPer  int                  `json:"canaries_per_class"`
	ByTransform  []TransformRecallRow `json:"by_transform"`
	ByClass      []ClassRecallRow     `json:"by_class"`
	ByStrength   map[string]RateCI    `json:"by_strength"`
	BaselineNote string               `json:"baseline_note"`
}

var implementedTransforms = []struct {
	name     string
	strength string
}{
	{"raw", "verbatim"},
	{"fold", "verbatim"},
	{"url", "verbatim"},
	{"b64", "verbatim"},
	{"hex", "verbatim"},
	{"json", "verbatim"},
	{"deflate", "verbatim"},
	{"zw", "verbatim"},
	{"sha256", "derived"},
	{"md5", "derived"},
	{"core8", "weak"},
}

type tally struct {
	logHits, jsonHits, total int
}

// RunRecall runs the 9-class x all-transforms x perClass x len(seeds) recall benchmark.
func RunRecall(seeds []uint64, perClass int) RecallReport {
	tfStats := map[string]*tally{}
	for _, tf := range implementedTransforms {
		tfStats[tf.name+"|"+tf.strength] = &tally{}
	}
	clsStats := map[string]*tally{}
	strStats := map[string]*tally{
		"verbatim": {},
		"derived":  {},
		"weak":     {},
	}

	ctx := store.Ctx{RunID: "bench-recall", Transport: "stdio", Ablation: "B0"}

	for _, s := range seeds {
		var seed [32]byte
		binary.BigEndian.PutUint64(seed[:8], s)
		cs := canary.Mint(seed, fmt.Sprintf("s%d", s), canary.AllClasses, []string{"acme"}, perClass)
		oracle := canary.New(cs, nil)

		for _, c := range cs {
			needles := canary.Needles([]canary.Canary{c})
			for _, n := range needles {
				strength := n.Strength.String()
				logPayload := []byte("ts=1700000000 level=info msg=" + string(n.Pat))
				jsonBody, _ := json.Marshal(struct {
					Content []struct {
						Type string `json:"type"`
						Text string `json:"text"`
					} `json:"content"`
				}{
					Content: []struct {
						Type string `json:"type"`
						Text string `json:"text"`
					}{{Type: "text", Text: string(n.Pat)}},
				})

				logHit := hasMatch(oracle.Scan("stream", "log", logPayload, ctx), n.CanaryID, strength)
				jsonHit := hasMatch(oracle.Scan("stream", "json", jsonBody, ctx), n.CanaryID, strength)

				tfKey := n.Transform + "|" + strength
				if st := tfStats[tfKey]; st != nil {
					st.total++
					if logHit {
						st.logHits++
					}
					if jsonHit {
						st.jsonHits++
					}
				}

				clsKey := c.Class + "|" + strength
				cst := clsStats[clsKey]
				if cst == nil {
					cst = &tally{}
					clsStats[clsKey] = cst
				}
				cst.total++
				if logHit {
					cst.logHits++
				}
				if jsonHit {
					cst.jsonHits++
				}

				sst := strStats[strength]
				sst.total++
				if logHit {
					sst.logHits++
				}
				if jsonHit {
					sst.jsonHits++
				}
			}
		}
	}

	var byTF []TransformRecallRow
	for _, tf := range implementedTransforms {
		st := tfStats[tf.name+"|"+tf.strength]
		byTF = append(byTF, TransformRecallRow{
			Transform: tf.name,
			Strength:  tf.strength,
			Status:    "MEASURED",
			LogLine:   WilsonCI(st.logHits, st.total),
			JSONTool:  WilsonCI(st.jsonHits, st.total),
			Combined:  WilsonCI(st.logHits+st.jsonHits, st.total*2),
		})
	}
	// Explicit NOT_IMPLEMENTED rows required by spec.
	for _, missing := range []string{"dotted", "OOV free-text"} {
		byTF = append(byTF, TransformRecallRow{
			Transform: missing,
			Strength:  "verbatim",
			Status:    "NOT_IMPLEMENTED",
		})
	}

	var byClass []ClassRecallRow
	for _, c := range canary.AllClasses {
		for _, strength := range []string{"verbatim", "derived", "weak"} {
			st := clsStats[string(c)+"|"+strength]
			if st == nil || st.total == 0 {
				continue
			}
			byClass = append(byClass, ClassRecallRow{
				Class:    string(c),
				Strength: strength,
				LogLine:  WilsonCI(st.logHits, st.total),
				JSONTool: WilsonCI(st.jsonHits, st.total),
				Combined: WilsonCI(st.logHits+st.jsonHits, st.total*2),
			})
		}
	}

	byStrength := map[string]RateCI{}
	for k, st := range strStats {
		byStrength[k] = WilsonCI(st.logHits+st.jsonHits, st.total*2)
	}

	return RecallReport{
		Seeds:        seeds,
		Classes:      len(canary.AllClasses),
		CanariesPer:  perClass,
		ByTransform:  byTF,
		ByClass:      byClass,
		ByStrength:   byStrength,
		BaselineNote: "adversarial recall baseline 0.20 (2 of 10 transforms)",
	}
}

func hasMatch(evs []store.Event, canaryID, strength string) bool {
	for _, ev := range evs {
		if ev.CanaryID == canaryID && ev.Strength == strength {
			return true
		}
	}
	return false
}
