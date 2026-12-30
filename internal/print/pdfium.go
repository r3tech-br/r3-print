package print

import (
	"sync"
	"time"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/webassembly"
)

var (
	pdfOnce sync.Once
	pdfPool pdfium.Pool
	pdfInit error
)

func pdfInstance() (pdfium.Pdfium, error) {
	pdfOnce.Do(func() {
		pdfPool, pdfInit = webassembly.Init(webassembly.Config{
			MinIdle:  1,
			MaxIdle:  1,
			MaxTotal: 1,
		})
	})
	if pdfInit != nil {
		return nil, pdfInit
	}
	return pdfPool.GetInstance(30 * time.Second)
}