package knapsack_test

import (
	"bufio"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	actionCommit    = regexp.MustCompile(`^[0-9a-f]{40}$`)
	nextWorkflowJob = regexp.MustCompile(`(?m)^  [A-Za-z0-9_-]+:\s*$`)
)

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
	text := string(workflow)
	if !strings.Contains(text, "workflow_dispatch:") {
		t.Fatal("workflow contract omits manual dispatch")
	}
	lines := strings.Split(text, "\n")
	if !slices.ContainsFunc(lines, func(line string) bool {
		return strings.TrimSpace(line) == "- run: scripts/check.sh"
	}) {
		t.Fatal("workflow does not run the complete scripts/check.sh contract")
	}
	_, required, found := strings.Cut(text, "\n  required:\n")
	if !found {
		t.Fatal("workflow omits the required aggregation job")
	}
	if next := nextWorkflowJob.FindStringIndex(required); next != nil {
		required = required[:next[0]]
	}
	needs := ""
	for line := range strings.SplitSeq(required, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "needs:"); ok {
			needs = strings.Trim(strings.TrimSpace(value), "[]")
		}
	}
	if !slices.Contains(strings.Split(strings.ReplaceAll(needs, " ", ""), ","), "check") {
		t.Fatalf("required job needs %q, want it to include check", needs)
	}
	for _, want := range []string{
		"name: Required",
		"if: always()",
		`[[ "$result" != success && "$result" != skipped ]]`,
		"exit 1",
	} {
		if !strings.Contains(required, want) {
			t.Fatalf("required job omits %q", want)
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
