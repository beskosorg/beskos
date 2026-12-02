package provisioning

import (
	"context"
	"github.com/beskosorg/beskos/backend/internal/db"
)

// Self-hosted domains use Stalwart's own delivery and DKIM provisioning. The methods sit on
// relayConfig itself and reach Machine through the embedded field.
type relayConfig struct{}

func (relayConfig) usesRelay() bool                                           { return false }
func (relayConfig) verifyRelayIdentity(context.Context, string) (bool, error) { return true, nil }
func (relayConfig) prepareRelayZone(_ context.Context, _ db.Domain, zone string) (string, error) {
	return zone, nil
}
