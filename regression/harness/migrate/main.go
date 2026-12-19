package main

import (
	"fmt"
	"os"

	"github.com/gin-gonic/gin"

	data "pod2/internal/data"
	podlog "pod2/log"
)

// Small helper used by the regression harness to bring a cloned test database
// to the schema expected by pod2 before the baseline SQL is applied.
func main() {
	dsn := os.Getenv("POD2_TEST_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "POD2_TEST_DSN is not set")
		os.Exit(1)
	}
	gin.SetMode(gin.ReleaseMode)
	podlog.InitLog()
	data.Database(dsn)
	fmt.Println("pod2 test database schema migrated")
}
