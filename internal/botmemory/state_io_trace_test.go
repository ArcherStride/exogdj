// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package botmemory

import (
	"os"
	"testing"

	"github.com/caelis-labs/caelis-bot/internal/testutil"
)

func TestMain(m *testing.M) { os.Exit(testutil.RunStateIOTrace(m, "botmemory")) }
