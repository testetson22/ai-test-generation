package agentworker

import (
	"os"
	"testing"
)

type stubCodec struct{}

func (stubCodec) AdapterID() string                                    { return "java-junit-v1" }
func (stubCodec) ValidatePhaseOutput(Task, []byte) ([]string, error) { return nil, nil }

func TestValidateTargetWorkerResult(t *testing.T) {
	rawTask, err := os.ReadFile("/var/folders/dd/3_szlf_j2td6jctv5_q7mxp00000gn/T/kilo/target-task.json")
	if err != nil {
		t.Fatal(err)
	}
	rawResult, err := os.ReadFile("/var/folders/dd/3_szlf_j2td6jctv5_q7mxp00000gn/T/kilo/target-worker-result.json")
	if err != nil {
		t.Fatal(err)
	}
	var task Task
	if err := strictJSON(rawTask, &task); err != nil {
		t.Fatalf("task decode: %v", err)
	}
	if _, err := validateResult(rawResult, rawTask, task, stubCodec{}); err != nil {
		t.Fatalf("VALIDATION FAILURE: %v", err)
	}
	t.Log("VALIDATION PASSED")
}
