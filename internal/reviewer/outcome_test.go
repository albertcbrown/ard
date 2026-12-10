package reviewer

import "github.com/albertcbrown/ard/internal/controller"

// The command center reads each claiming loop's last tick through this.
var _ controller.OutcomeReporter = (*Loop)(nil)
