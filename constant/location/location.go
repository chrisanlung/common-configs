package location

import (
	"github.com/yourorg/common-configs/constant/timezone"
	"github.com/yourorg/common-configs/log"
	"context"
	"time"
)

var (
	AsiaJakarta *time.Location
)

func init() {
	ctx := context.Background()

	var err error
	AsiaJakarta, err = time.LoadLocation(timezone.AsiaJakarta)
	if err != nil {
		log.Fatal(ctx, err, "Failed to load location Asia/Jakarta")
		return
	}
}
