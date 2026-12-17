package taskfsm

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"pod2/internal/model/taskmodel"
	"pod2/taskstatus"
)

func TestMainMachineTransitions(t *testing.T) {
	cases := []struct {
		from  string
		event Event
		want  string
		ok    bool
	}{
		{"Raw", EvDispatch, "Dispatched", true},
		{"Dispatched", EvSubtasksGenerated, "AgvMoving", true},
		{"AgvArrived", EvDockingStarted, "Docking", true},
		{"Docking", EvDockingCompleted, "DockingCompleted", true},
		{"DockingCompleted", EvContinue, "AgvContinue", true},
		{"DockingCompleted", EvMoveToRepair, "AgvMovingToRepair", true},
		{"AgvContinue", EvContinueCompleted, "Finished", true},
		{"AgvArrived", EvAgvMovingTimeout, "Failed", true},
		{"Finished", EvAgvMovingTimeout, "Failed", true},
		{"24", EvDockingTimeoutRaceFinished, "Finished", true},
		{"Failed", EvFrontEndCancel, "frontCancel", true},
		{"Finished", EvFrontEndCancel, "frontCancel", true},
		{"Docking", EvFrontEndCancel, "", false},
		{"24", EvRcsTaskCancelled, "RCSCancel", true},
		{"Finished", EvRcsTaskCancelled, "", false},
		{"frontCancel", EvRcsTaskCancelled, "", false},
		{"Raw", EvDockingCompleted, "", false},
	}
	for _, tc := range cases {
		got, ok := mainMachine.Next(tc.from, tc.event)
		if ok != tc.ok || got != tc.want {
			t.Errorf("main Next(%q, %q) = (%q, %v), want (%q, %v)", tc.from, tc.event, got, ok, tc.want, tc.ok)
		}
	}
}

func TestFrontEndCancelAllowedFromEveryStateExceptDocking(t *testing.T) {
	for _, state := range mainMachine.States {
		to, ok := mainMachine.Next(state, EvFrontEndCancel)
		if state == "Docking" {
			if ok {
				t.Errorf("front-end cancel must not be allowed from Docking, got %q", to)
			}
			continue
		}
		if state == "frontCancel" {
			continue
		}
		if !ok || to != "frontCancel" {
			t.Errorf("front-end cancel from %q = (%q, %v), want frontCancel", state, to, ok)
		}
	}
}

func TestAgvMachineTransitions(t *testing.T) {
	cases := []struct {
		from  string
		event Event
		want  string
		ok    bool
	}{
		{"AgvMoving", EvArrivedAtPort, "AgvArrived", true},
		{"AgvArrived", EvContinue, "AgvContinue", true},
		{"AgvArrived", EvMoveToRepair, "AgvMovingToRepair", true},
		{"AgvMovingToRepair", EvArrivedInRepair, "AgvArrivedInRepair", true},
		{"AgvArrivedInRepair", EvLeaveRepair, "AgvContinue", true},
		{"AgvContinue", EvContinueCompleted, "Finished", true},
		{"Finished", EvCancelled, "Failed", true},
		{"Failed", EvAbortedFinished, "Finished", true},
		{"", EvCancelled, "Failed", true}, // legacy empty status is still cancellable
		{"Finished", EvArrivedAtPort, "", false},
	}
	for _, tc := range cases {
		got, ok := agvMachine.Next(tc.from, tc.event)
		if ok != tc.ok || got != tc.want {
			t.Errorf("agv Next(%q, %q) = (%q, %v), want (%q, %v)", tc.from, tc.event, got, ok, tc.want, tc.ok)
		}
	}
}

func TestRollerAndTcsMachinesShareRules(t *testing.T) {
	for name, m := range map[string]*Machine{"roller": rollerMachine, "tcs": tcsMachine} {
		cases := []struct {
			from  string
			event Event
			want  string
			ok    bool
		}{
			{"Ready", EvDockingStarted, "Docking", true},
			{"Docking", EvAllFloorsFinished, "DockingCompleted", true},
			{"Finished", EvAllFloorsFinished, "DockingCompleted", true},
			{"Failed", EvAllFloorsFinished, "DockingCompleted", true},
			{"DockingCompleted", EvContinueCompleted, "Finished", true},
			{"Finished", EvCancelled, "Failed", true},
			{"Failed", EvAbortedFinished, "Finished", true},
			{"Finished", EvDockingStarted, "", false},
		}
		for _, tc := range cases {
			got, ok := m.Next(tc.from, tc.event)
			if ok != tc.ok || got != tc.want {
				t.Errorf("%s Next(%q, %q) = (%q, %v), want (%q, %v)", name, tc.from, tc.event, got, ok, tc.want, tc.ok)
			}
		}
	}
}

func TestMachinesAreSelfConsistent(t *testing.T) {
	machines := []*Machine{mainMachine, agvMachine, rollerMachine, tcsMachine}
	for _, m := range machines {
		if m.Initial == "" {
			t.Errorf("%s: missing initial state", m.Entity)
		}
		states := map[string]bool{}
		for _, s := range m.States {
			if states[s] {
				t.Errorf("%s: duplicate state %q", m.Entity, s)
			}
			states[s] = true
		}
		if !states[m.Initial] {
			t.Errorf("%s: initial state %q not in states", m.Entity, m.Initial)
		}
		seen := map[string]bool{}
		for _, tr := range m.Transitions {
			key := tr.From + "\x00" + string(tr.Event)
			if seen[key] {
				t.Errorf("%s: duplicate transition (%q, %q)", m.Entity, tr.From, tr.Event)
			}
			seen[key] = true
			if !states[tr.From] {
				t.Errorf("%s: transition from unknown state %q", m.Entity, tr.From)
			}
			if !states[tr.To] {
				t.Errorf("%s: transition to unknown state %q", m.Entity, tr.To)
			}
		}
	}
}

// TestNoDirectTaskStatusWrites is the enforcement gate: lifecycle statuses of
// the four task tables can only be written from the taskfsm package. Composite
// literals of read-only task DTOs are not database writes and are ignored.
func TestNoDirectTaskStatusWrites(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}

	var violations []string
	fset := token.NewFileSet()
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "regression" || name == "pkg" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, "internal/biz/taskfsm/") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.AssignStmt:
				for _, lhs := range x.Lhs {
					sel, ok := lhs.(*ast.SelectorExpr)
					if !ok {
						continue
					}
					id, ok := sel.X.(*ast.Ident)
					if !ok {
						continue
					}
					if isManagedStatusField(sel.Sel.Name) && isTaskVariable(id.Name, sel.Sel.Name) {
						pos := fset.Position(x.Pos())
						violations = append(violations, rel+":"+strconv.Itoa(pos.Line)+": direct status assignment")
					}
				}
			case *ast.CompositeLit:
				if isTaskDTOType(file, x.Type) {
					return true
				}
				if !isTaskTypeName(taskTypeName(x.Type)) {
					return true
				}
				for _, elt := range x.Elts {
					kv, ok := elt.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					key, ok := kv.Key.(*ast.Ident)
					if ok && isManagedStatusField(key.Name) {
						pos := fset.Position(x.Pos())
						violations = append(violations, rel+":"+strconv.Itoa(pos.Line)+": status in task literal")
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) > 0 {
		t.Fatalf("task status can only be written by taskfsm:\n%s", strings.Join(violations, "\n"))
	}
}

// TestTaskDaoUpdatesOmitStatusFields ensures the generic whole-model task
// updates cannot overwrite lifecycle status, and that the old status-only
// update helpers stay deleted.
func TestTaskDaoUpdatesOmitStatusFields(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		file string
		omit string
	}{
		{"internal/data/taskdao/mainTask.go", `Omit("Status")`},
		{"internal/data/taskdao/agvTask.go", `Omit("TaskStatus")`},
		{"internal/data/taskdao/rollerTask.go", `Omit("RollerTaskStatus")`},
		{"internal/data/taskdao/tcsTask.go", `Omit("PortTaskStatus")`},
	}
	for _, check := range checks {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(check.file)))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), check.omit) {
			t.Errorf("%s: missing %s; generic task update could overwrite lifecycle status", check.file, check.omit)
		}
	}
	mainDAO, err := os.ReadFile(filepath.Join(root, "internal", "data", "taskdao", "mainTask.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{") UpdateMainTaskStatus(", ") UpdateDockingStart("} {
		if strings.Contains(string(mainDAO), removed) {
			t.Errorf("obsolete status-writing DAO helper still present: %s", removed)
		}
	}
}

func TestConstructorsSetInitialStates(t *testing.T) {
	if got := NewMainTask(taskmodel.MainTask{}).Status; got != taskstatus.Raw {
		t.Errorf("NewMainTask status = %q, want %q", got, taskstatus.Raw)
	}
	if got := NewAgvTask(taskmodel.AgvTask{}).TaskStatus; got != taskstatus.AgvMoving {
		t.Errorf("NewAgvTask status = %q, want %q", got, taskstatus.AgvMoving)
	}
	if got := NewRollerTask(taskmodel.RollerTask{}).RollerTaskStatus; got != taskstatus.DeviceTaskStatus4Ready {
		t.Errorf("NewRollerTask status = %q, want %q", got, taskstatus.DeviceTaskStatus4Ready)
	}
	if got := NewTcsTask(taskmodel.TcsTask{}).PortTaskStatus; got != taskstatus.DeviceTaskStatus4Ready {
		t.Errorf("NewTcsTask status = %q, want %q", got, taskstatus.DeviceTaskStatus4Ready)
	}
}

func TestIgnoredNoopClassification(t *testing.T) {
	if !IsIgnoredNoop(EvCancelled, "Failed") {
		t.Error("cancelling an already Failed task should be an idempotent no-op")
	}
	if !IsIgnoredNoop(EvAbortedFinished, "Finished") {
		t.Error("finishing an already Finished task should be an idempotent no-op")
	}
	if IsIgnoredNoop(EvCancelled, "Finished") {
		t.Error("an unexpected rejected cancellation must not be reported as success")
	}
	if IsIgnoredNoop(EvContinueCompleted, "Failed") {
		t.Error("a rejected continue-completion from Failed must not be reported as success")
	}
}

func isManagedStatusField(name string) bool {
	switch name {
	case "Status", "TaskStatus", "PortTaskStatus", "RollerTaskStatus":
		return true
	}
	return false
}

func isTaskVariable(name, field string) bool {
	lower := strings.ToLower(name)
	if strings.Contains(lower, "idle") || strings.Contains(lower, "history") {
		return false
	}
	return strings.Contains(lower, "task")
}

func taskTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return t.Sel.Name
	}
	return ""
}

func isTaskTypeName(name string) bool {
	switch name {
	case "MainTask", "AgvTask", "RollerTask", "TcsTask":
		return true
	}
	return false
}

func isTaskDTOType(file *ast.File, expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	for _, imp := range file.Imports {
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil || !strings.HasSuffix(importPath, "/internal/biz/task") {
			continue
		}
		name := path.Base(importPath)
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if name == pkg.Name {
			return true
		}
	}
	return false
}
