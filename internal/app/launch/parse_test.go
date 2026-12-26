package launch

import "testing"

func TestParseLaunchArgs(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want Options
	}{
		{"none", nil, Options{}},
		{"sandbox", []string{"--sandbox"}, Options{Mode: Sandbox}},
		{"sandbox seed eq", []string{"--sandbox=427"}, Options{Mode: Sandbox, Seed: 427, SeedSet: true}},
		{"sandbox seed space", []string{"--sandbox", "427"}, Options{Mode: Sandbox, Seed: 427, SeedSet: true}},
		{"game", []string{"--game"}, Options{Mode: Game}},
		{"game seed", []string{"--game=12345"}, Options{Mode: Game, Seed: 12345, SeedSet: true}},
		{"game seed space", []string{"--game", "12345"}, Options{Mode: Game, Seed: 12345, SeedSet: true}},
		{"separate seed", []string{"--seed", "99", "--sandbox"}, Options{Mode: Sandbox, Seed: 99, SeedSet: true}},
		{"save", []string{"--save=my-slot"}, Options{Save: "my-slot"}},
		{"save and game", []string{"--game=5", "--save", "my-slot"}, Options{Mode: Game, Seed: 5, SeedSet: true, Save: "my-slot"}},
		{"ignores engine flags", []string{"-test.run", "TestX", "--unknown", "--sandbox"}, Options{Mode: Sandbox}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Parse(tc.args); got != tc.want {
				t.Fatalf("Parse(%v) = %+v, want %+v", tc.args, got, tc.want)
			}
		})
	}
}
