package perfcheck

import (
	"testing"

	_ "github.com/nsgo-dev/nsgo"

	arreview "valleyhaven/internal/artreview"
)

func TestMain(m *testing.M) { arreview.RunTestMain(m) }
