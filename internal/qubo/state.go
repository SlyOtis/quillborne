package qubo

import (
	"github.com/nimling/nimbody/v2/cli"
)

var stateCmd = cli.StateCommand(client.Send, &output)
