// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package bot

import "github.com/caelis-labs/caelis-bot/internal/replyroute"

func (r *Runtime) ConfigureReplyRoutes(routes *replyroute.Store) {
	r.step.Lock()
	defer r.step.Unlock()
	r.replyRoutes = routes
}
