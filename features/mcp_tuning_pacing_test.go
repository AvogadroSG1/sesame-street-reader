package features

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"
)

func TestTuningPacingAssetsMeasureInTheirStatedDirection(t *testing.T) {
	root := t.TempDir()
	w := &world{work: root, config: filepath.Join(root, "config")}
	env := append(w.baseEnv(), "SESAME_SIDECAR_PYTHON="+filepath.Join(root, "unavailable-python"))
	type score struct {
		mean float64
		max  int64
	}
	measure := func(name string) score {
		t.Helper()
		asset := filepath.Join("..", "internal", "mcpserver", "tuning", name)
		markdown, err := os.ReadFile(asset)
		if err != nil {
			t.Fatal(err)
		}
		// Isolate the shipped asset from user sets and project-folder overrides.
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, markdown, 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), binary, "cogload", "--json", path)
		cmd.Env, cmd.Dir = env, root
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("measuring %s: %v", name, err)
		}
		result := gjson.ParseBytes(out)
		sets := result.Get("vocabulary.sets").Array()
		if len(sets) == 0 {
			t.Fatal("measurement did not load built-in Vocabulary Sets")
		}
		for _, set := range sets {
			if set.Get("source").String() != "built-in" {
				t.Fatalf("measurement used a non-built-in Vocabulary Set for %s", name)
			}
		}
		return score{
			mean: result.Get("document.mean_sentence_length").Float(),
			max:  result.Get("document.max_sentence_length.words").Int(),
		}
	}
	short := measure("sentence-pacing-shortest.md")
	long := measure("sentence-pacing-longest.md")
	if short.mean <= 0 || short.max <= 0 || long.mean <= short.mean || long.max <= short.max {
		t.Errorf("mean/max sentence length must increase from Shortest to Longest: got %+v then %+v", short, long)
	}
}
