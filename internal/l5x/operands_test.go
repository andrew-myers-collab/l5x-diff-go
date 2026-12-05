package l5x

import (
	"reflect"
	"testing"
)

func TestOperands(t *testing.T) {
	cases := []struct {
		text string
		want []string
	}{
		{"XIC(Start_PB)XIO(Stop_PB)OTE(Motor_Run);", []string{"Start_PB", "Stop_PB", "Motor_Run"}},
		{"GRT(Tank_Level,80.0)MOV(1e5,X);", []string{"Tank_Level", "X"}},
		{"XIC(Pack_Counter.DN)RES(Pack_Counter);", []string{"Pack_Counter.DN", "Pack_Counter"}},
		{"CTU(Cnt,?,?);", []string{"Cnt"}},
		{"", nil},
	}
	for _, tc := range cases {
		want := map[string]bool{}
		for _, w := range tc.want {
			want[w] = true
		}
		if got := Operands(tc.text); !reflect.DeepEqual(got, want) {
			t.Errorf("Operands(%q) = %v, want %v", tc.text, got, want)
		}
	}
}

func TestOperandDetail(t *testing.T) {
	cases := []struct{ old, new, want string }{
		{"XIC(b_Tag)XIC(Zeta)OTE(Motor_Run);", "XIC(alpha)XIC(Zeta)XIC(Aux_Run)OTE(Beta);", "+alpha +Aux_Run +Beta -b_Tag -Motor_Run"},
		{"XIC(motor_run);", "XIC(Motor_Run);", ""},
		{"XIC(Guard_OK)OTE(Motor_Run);", "XIC(Guard_OK)OTE(Aux_Run);", "+Aux_Run -Motor_Run"},
	}
	for _, tc := range cases {
		if got := OperandDetail(tc.old, tc.new); got != tc.want {
			t.Errorf("OperandDetail(%q, %q) = %q, want %q", tc.old, tc.new, got, tc.want)
		}
	}
}
