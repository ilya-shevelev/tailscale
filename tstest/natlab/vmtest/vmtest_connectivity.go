// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package vmtest

import (
	"fmt"
	"time"
)

type AddNodeFunc func(*Env) *Node

func (env *Env) RunConnectivityTest(name string, pingRoute PingRoute, addNode ...AddNodeFunc) {
	for _, addF := range addNode {
		addF(env)
	}

	discoPingStep := env.AddStep(
		fmt.Sprintf("[%s] Ping a → b Disco (want %s)", name, pingRoute))
	env.Start()

	discoPingStep.Begin()
	if err := env.PingExpect(env.nodes[0], env.nodes[1], pingRoute, 30*time.Second); err != nil {
		discoPingStep.End(err)
		env.t.Error(err)
	}
	discoPingStep.End(nil)
}

func (env *Env) NumNodes() int {
	return len(env.nodes)
}
