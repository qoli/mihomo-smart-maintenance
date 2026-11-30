package dns

import (
	"context"
	D "github.com/miekg/dns"
	"testing"
)

func replyQuery(name string) *D.Msg { m := new(D.Msg); m.SetQuestion(name, D.TypeA); return m }

func TestSmartDoHRejectsUnusableBackupReplies(t *testing.T) {
	req := replyQuery("same.example.")
	valid := new(D.Msg)
	valid.SetReply(req)
	for _, mode := range []string{"nil", "not-response", "wrong-question", "servfail", "refused", "transport"} {
		t.Run(mode, func(t *testing.T) {
			r := doHResult{msg: valid.Copy()}
			switch mode {
			case "nil":
				r.msg = nil
			case "not-response":
				r.msg.Response = false
			case "wrong-question":
				r.msg.Question[0].Name = "different.example."
			case "servfail":
				r.msg.Rcode = D.RcodeServerFailure
			case "refused":
				r.msg.Rcode = D.RcodeRefused
			case "transport":
				r.err = context.Canceled
			}
			if err := checkDoHRecoveryReply(req, r); err == nil {
				t.Fatal("unusable reply accepted")
			}
		})
	}
	if err := checkDoHRecoveryReply(req, doHResult{msg: valid}); err != nil {
		t.Fatal(err)
	}
}
