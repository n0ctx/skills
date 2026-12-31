package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/chromedp/chromedp"
)

type loginQR struct {
	path      string
	published bool
	start     time.Time
}

func (q *loginQR) remove() {
	if q.published {
		_ = os.Remove(q.path)
	}
}

// Copy only the official image, never the surrounding page or its credentials.
// Use the full intrinsic image, with a white quiet zone, not viewport coordinates.
const qrImageJS = `(()=>{
 if(location.origin!=='https://www.xiaohongshu.com')return '';
 if(/二维码已过期|二维码已失效/.test(document.body?.innerText||''))return 'expired';
 const el=document.querySelector('img.qrcode-img');
 if(!el?.naturalWidth||el.naturalWidth!==el.naturalHeight||!el.getClientRects().length)return '';
 const canvas=document.createElement('canvas');canvas.width=canvas.height=672;
 const g=canvas.getContext('2d');g.imageSmoothingEnabled=false;g.fillStyle='white';g.fillRect(0,0,672,672);
 g.drawImage(el,80,80,512,512);return canvas.toDataURL('image/png').split(',')[1];
})()`

func (q *loginQR) update(ctx context.Context) error {
	if q.published {
		var expired bool
		if chromedp.Run(ctx, chromedp.Evaluate(`/二维码已过期|二维码已失效/.test(document.body?.innerText||'')`, &expired)) == nil && expired {
			return failure{"qr_expired", "QR expired; start a new login when ready"}
		}
		return nil
	}
	if q.start.IsZero() {
		q.start = time.Now()
	}
	if time.Since(q.start) > 25*time.Second {
		return failure{"qr_unavailable", "official QR image unavailable; use xhs login in a visible desktop session"}
	}
	var image string
	if chromedp.Run(ctx, chromedp.Evaluate(qrImageJS, &image)) != nil || image == "" {
		return nil
	}
	if image == "expired" {
		return failure{"qr_expired", "QR expired; start a new login when ready"}
	}
	data, e := base64.StdEncoding.DecodeString(image)
	if e != nil || len(data) > 2<<20 {
		return formatFailure
	}
	file, e := os.CreateTemp(filepath.Dir(q.path), ".qr-")
	if e != nil {
		return stateFailure
	}
	defer os.Remove(file.Name())
	_, e = file.Write(data)
	if file.Close() != nil || e != nil || os.Rename(file.Name(), q.path) != nil {
		return stateFailure
	}
	q.published = true
	fmt.Fprintln(os.Stderr, "Scan the temporary login QR with the Xiaohongshu app:", q.path)
	return nil
}
