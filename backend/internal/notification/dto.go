package notification

// SubscribeRequest mirrors the browser's PushSubscription.toJSON(), so the
// frontend can post it as-is. The keys are unpadded base64url.
type SubscribeRequest struct {
	Endpoint string `json:"endpoint" binding:"required,url,max=2048"`
	Keys     struct {
		P256dh string `json:"p256dh" binding:"required,base64rawurl,max=200"`
		Auth   string `json:"auth" binding:"required,base64rawurl,max=100"`
	} `json:"keys"`
}

type UnsubscribeRequest struct {
	Endpoint string `json:"endpoint" binding:"required,max=2048"`
}

type VAPIDPublicKeyResponse struct {
	PublicKey string `json:"public_key"`
}
