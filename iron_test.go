package ironworld

import (
	"encoding/json"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

func model(t *testing.T, args ...string) []string {
	t.Helper()
	cmd := exec.Command("lean", append([]string{"-DwarningAsError=true", "--run", "pack/Iron.lean"}, args...)...)
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Lean: %s (%v)", data, err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	for _, name := range []string{"success", "rejection", "once"} {
		if len(rows) == 0 || rows[0] != "'"+name+"' depends on axioms: [propext]" {
			t.Fatalf("unexpected proof %s: %v", name, rows)
		}
		rows = rows[1:]
	}
	return rows
}

func policy(t *testing.T) (*starlark.Thread, starlark.StringDict) {
	t.Helper()
	thread := &starlark.Thread{Name: "iron"}
	thread.SetMaxExecutionSteps(100000)
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/iron.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return thread, g
}

// specscore:verifies feature/iron-world#ac:iron
func TestPermissions(t *testing.T) {
	rows := model(t)
	th, g := policy(t)
	var expected []string
	for _, kind := range []string{"city", "recruit", "other"} {
		for _, funds := range []string{"funded", "short"} {
			facts := kind + " " + funds
			got, err := starlark.Call(th, g["propose"], starlark.Tuple{starlark.String(kind), starlark.String(funds)}, nil)
			if err != nil {
				t.Fatal(err)
			}
			want := "allowed"
			effect := "spent|iron-world#req:iron iron.allowed " + facts
			if kind != "other" && funds == "short" {
				want = "short"
				effect = "ready"
			}
			if got != starlark.String(want) {
				t.Fatalf("%s: %v, want %s", facts, got, want)
			}
			// The engine owns slot transitions and events. Check the Lean output
			// format against that contract before the host's real CLI comparison.
			expected = append(expected, facts+" ready|"+want+"|"+effect, facts+" spent|spent|spent")
		}
	}
	if strings.Join(rows, "\n") != strings.Join(expected, "\n") {
		t.Fatal(rows)
	}
}

// specscore:verifies feature/iron-world#ac:iron
func TestBoardCallbacks(t *testing.T) {
	for _, mode := range []string{"setup", "placed"} {
		t.Run(mode, func(t *testing.T) { checkCallbacks(t, mode) })
	}
}

func checkCallbacks(t *testing.T, mode string) {
	t.Helper()
	th, g := policy(t)
	g["placed"] = starlark.Bool(mode == "placed")
	const fixture = `
def exercise():
    starts = []
    summaries = []
    for count in [2,3,4]:
        tail = [2,0] if placed else []
        costs = {"city":[1,3,0,0]+tail,"recruit":[1,1,0,0]+tail,"promote":[0,2,0,0]+tail,"farm":[1,1,1,0]+tail}
        seats = range(1, count+1)
        s = {"bank":[[]]+[[p,2,1,0]+tail for p in seats],"cost":costs}
        if placed:
            s["opening"] = 0
            s["terrain"] = [[0,8]]*9 + [[-1,0]] + [[1,6]]*9
        terrain = setup(s)
        if costs != {"city":[1,3,0,1]+tail,"recruit":[1,1,0,1]+tail,"promote":[0,2,0,0]+tail,"farm":[1,1,1,0]+tail}:
            fail("bad cost")
        if placed and s["terrain"] != [[0,8]]*9 + [[-1,0]] + [[1,6]]*9:
            fail("only Standard applies the overlay")
        expected = {9:3} if placed else {3:3,6:3,12:3,15:3}
        if s["bank"] != [[]]+[[p,2,1,1]+tail for p in seats] or terrain != expected:
            fail("bad resources")
        summaries = [[[i,terrain[i]] for i in sorted(terrain)], [costs[k][3] for k in ["city","recruit","promote"]]]
        starts.append([s["bank"][p][3] for p in seats])
        for p in seats:
            s["p"] = p
            for amount in [0,1,2]:
                for q in seats:
                    s["bank"][q][3] = amount if q == p else (0 if amount else 1)
                before = str(s)
                for k in ["city","recruit","farm","settle","promote","metropolis","trade","attack",
                          "wait","road","remove","move","capture","defeat"]:
                    if permit(s,[k]) != (amount > 0 or k not in ["city","recruit"]):
                        fail("bad permission", k, p, amount)
                if offers(s) != []:
                    fail("unexpected actions")
                for i in range(19):
                    produce(s,i)
                apply(s,["farm",3])
                if str(s) != before:
                    fail("side effect outside setup")
    return summaries + starts

summary = exercise()
`
	result, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "board.star", fixture, g)
	if err != nil {
		t.Fatal(err)
	}
	rows := model(t, mode)
	expected := "[" + strings.Join(rows, ", ") + "]"
	if result["summary"].String() != expected {
		t.Fatalf("%v vs %s", result["summary"], expected)
	}
}

func TestManifest(t *testing.T) {
	data, err := os.ReadFile("pack/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var meta struct {
		ID, Rule         string
		Revision         int
		Provides         []string
		Requires, Proofs []string
		Action           struct {
			Name, Accept, Event, Metric string
			Inputs                      [][]string
			Reject                      []string
		}
		Successes int
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		t.Fatal(err)
	}
	a := meta.Action
	if meta.ID != "iron-world" || meta.Rule != "iron-world#req:iron" || meta.Revision != 1 ||
		!slices.Equal(meta.Requires, []string{"match.local@2"}) || !slices.Equal(meta.Provides, []string{"terrain.iron@1"}) ||
		!slices.Equal(meta.Proofs, []string{"success", "rejection", "once"}) || meta.Successes != 4 {
		t.Fatalf("unexpected metadata: %+v", meta)
	}
	if a.Name != "iron" || a.Accept != "allowed" || a.Event != "iron.allowed" || a.Metric != "iron.permissions" ||
		!reflect.DeepEqual(a.Inputs, [][]string{{"city", "recruit", "other"}, {"funded", "short"}}) ||
		!slices.Equal(a.Reject, []string{"short"}) {
		t.Fatalf("unexpected action: %+v", a)
	}
}
