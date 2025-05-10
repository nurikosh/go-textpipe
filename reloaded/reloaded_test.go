package reloaded

import (
	"testing"

	helper "go-reloaded/funcs"
)

func TestPipeline(t *testing.T) {
	for i, tc := range TestCases {
		t.Run(tc.Input, func(t *testing.T) {
			got := helper.RunPipeline(tc.Input)
			if got != tc.Output {
				t.Errorf("case #%d failed:\n input:  %q\n want:   %q\n got:    %q",
					i, tc.Input, tc.Output, got)
			}
		})
	}
}
