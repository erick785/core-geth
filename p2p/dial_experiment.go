package p2p

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// [DL-ATTACK-EXP] Optional experiment switch. The dial history blocks dialing a
// node again until it expires; lowering it to 200ms makes active experiment
// nodes retry a rejected victim dial quickly. The default is unchanged.
const dialHistoryExpirationEnv = "CORE_GETH_P2P_DIAL_HISTORY_MS"

func experimentalDialHistoryExpiration() (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(dialHistoryExpirationEnv))
	if raw == "" || raw == "0" {
		return 0, nil
	}
	ms, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || ms <= 0 || ms > 60000 {
		return 0, fmt.Errorf("%s must be an integer between 1 and 60000 milliseconds", dialHistoryExpirationEnv)
	}
	return time.Duration(ms) * time.Millisecond, nil
}
