package emailqueue

type EmailJob struct {
	To           string `json:"to"`
	RecieverName string `json:"receiver_name"`
	Token        string `json:"token"`
	Type         string `json:"type"`
	Retries      int    `json:"retries"`
}
