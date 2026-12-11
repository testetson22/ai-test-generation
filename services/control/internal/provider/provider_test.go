package provider

import (
	"strings"
	"testing"

	"github.com/project-lightpath/ai-test-generation/services/control/internal/artifact"
)

func TestSubmitRequestRequiresDigestBoundArtifactReferencesForDispatch(t *testing.T) {
	request := SubmitRequest{
		SubmissionToken: "submission-1", TaskID: "task-1", AttemptID: "attempt-1",
		TaskSpecDigest: digest("a"), ProfileID: "profile-1", ProfileVersion: "1.0.0", ProfileDigest: digest("b"),
	}
	if err := request.ValidateForDispatch(); err == nil {
		t.Fatal("dispatch accepted without artifact references")
	}

	request.TaskSpecArtifact = artifact.Reference{
		URI: "s3://atg-artifacts/task.json", Digest: request.TaskSpecDigest,
		MediaType: "application/json", SizeBytes: 10,
	}
	request.ProfileArtifact = artifact.Reference{
		URI: "s3://atg-artifacts/profile.json", Digest: request.ProfileDigest,
		MediaType: "application/vnd.atg.execution-profile+json",
	}
	if err := request.ValidateForDispatch(); err != nil {
		t.Fatalf("valid references rejected: %v", err)
	}

	request.ProfileArtifact.Digest = digest("c")
	if err := request.ValidateForDispatch(); err == nil {
		t.Fatal("dispatch accepted profile artifact with a different approved digest")
	}
}

func digest(char string) string { return "sha256:" + strings.Repeat(char, 64) }
