package parser

import (
	"strings"
	"testing"
	"time"
)

func TestValidateAgentQuery(t *testing.T) {
	limits:=AgentQueryLimits{MaxBytes:128,MaxNodes:20,MaxRange:5*time.Minute}
	for _,q:=range []string{"up","rate(http_requests_total[5m])","sum(up)"}{
		if err:=ValidateAgentQuery(q,limits);err!=nil{t.Errorf("rejected %q: %v",q,err)}
	}
	for _,q:=range []string{"rate(http_requests_total[6m])","max_over_time(up[5m:1m])","sum(","up"+strings.Repeat(" ",128)}{
		if err:=ValidateAgentQuery(q,limits);err==nil{t.Errorf("accepted %q",q)}
	}
	limits.MaxNodes=1
	if err:=ValidateAgentQuery("sum(up)",limits);err==nil{t.Fatal("accepted oversized AST")}
	limits.MaxNodes=0
	if err:=ValidateAgentQuery("up",limits);err==nil{t.Fatal("accepted invalid policy")}
}
