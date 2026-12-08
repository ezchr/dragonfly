package javasession

import (
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	v776 "github.com/ezchr/go-mcjava/v776"
)

// handleLegacy handles a packet of an older client version that the newest version (whose ids
// the session works in) does not have. id is the client's own packet id.
func (s *Session) handleLegacy(id int32, body []byte) error {
	if s.ver.Protocol == 776 && id == v776.ServerboundPlaySwing {
		// 26.2 sends swing for every arm swing (attacks and block hits too), where 26.3 sends
		// punch only for a swing at the air: show the swing, without the punch-air event.
		s.do(func(tx *world.Tx, c session.Controllable) { c.SwingArm() })
	}
	return nil
}

// is262 reports whether the client speaks 26.2 (776), whose layouts differ from 26.3s and 26.4s
// in the packets the session checks this for (sign update, animate, particles, position sync).
func (s *Session) is262() bool { return s.ver != nil && s.ver.Protocol < 777 }
