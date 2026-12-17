package knapsack_test

import (
	"bufio"
	"os"
	"regexp"
	"strings"
	"testing"
)

var actionCommit = regexp.MustCompile(`^[0-9a-f]{40}$`)

func TestWorkflowsPinExternalActionsByCommit(t *testing.T) {
	t.Parallel()
	if actions := pinnedWorkflowActions(t); len(actions) == 0 {
		t.Fatal("knapsack workflows contain no external actions")
	}
}

func TestWorkflowFailuresAreNotIgnored(t *testing.T) {
	t.Parallel()
	workflow, err := os.ReadFile(".github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(workflow), "continue-on-error") {
		t.Fatal("root workflow must not ignore failing steps")
	}
}

func TestWorkflowRunsRepositoryContract(t *testing.T) {
	t.Parallel()
	workflow, err := os.ReadFile(".github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		"workflow_dispatch:",
		"run: scripts/check.sh",
		"name: Required",
	} {
		if !strings.Contains(string(workflow), required) {
			t.Fatalf("workflow contract omits %q", required)
		}
	}
}

func pinnedWorkflowActions(t *testing.T) map[string]string {
	t.Helper()
	result := map[string]string{}
	for _, path := range []string{".github/workflows/ci.yml"} {
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			value, step := strings.CutPrefix(line, "- uses: ")
			if !step {
				value, step = strings.CutPrefix(line, "uses: ")
			}
			if !step || strings.HasPrefix(value, "./") {
				continue
			}
			reference, version, documented := strings.Cut(value, " # ")
			action, commit, pinned := strings.Cut(reference, "@")
			if action == "" || !pinned || !actionCommit.MatchString(commit) ||
				!documented || version == "" {
				t.Errorf("%s contains an unpinned action: %s", path, value)
				continue
			}
			pin := commit + " # " + version
			if previous, exists := result[action]; exists && previous != pin {
				t.Errorf("%s uses conflicting pins for %s", path, action)
				continue
			}
			result[action] = pin
		}
		if closeErr := file.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
	}

	return result
}
