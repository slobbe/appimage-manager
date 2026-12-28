package prompt

import (
	"context"
	"io"
	"strings"
	"testing"
)

func TestConfirmYesNo(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  bool
		err   error
	}{
		{"\n", false, nil}, {"n\n", false, nil}, {"maybe\n", false, nil},
		{"Y\n", true, nil}, {" yes ", true, nil}, {"", false, io.EOF},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var out strings.Builder
			got, err := ConfirmYesNo(context.Background(), strings.NewReader(tc.input), &out, "Update aim?", ConfirmOptions{})
			if got != tc.want || err != tc.err || out.String() != "Update aim? [y/N] \n" {
				t.Fatalf("got (%v, %v), output %q", got, err, out.String())
			}
		})
	}
}
