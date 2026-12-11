package middleware

import "testing"

func TestResVersionOverride(t *testing.T) {
	over := map[string]string{"5.1.0": "R2606002@new"}
	if got := resVersion("5.1.0", over); got != "R2606002@new" {
		t.Errorf("5.1.0: got %q", got)
	}
	if got := resVersion("2.4.50", over); got != "R2503400@ECHJFDbTeckkEeJ87vNcYZCeQA==" {
		t.Errorf("2.4.50: got %q", got)
	}
	if got := resVersion("5.1.0", nil); got != "R2606002@RQMqABAxdj0b5c8TKh4+PNDUYQ==" {
		t.Errorf("default: got %q", got)
	}
}
