package Parser

const Address string = "127.0.0.1"
const Port int = 727

var DOMAINS = []string{"mydomain.com", "myother.com"}

type HttpRequest struct {
	verb       string
	protocol   string
	dest       []string
	ext        string
	host       string
	language   string
	connection string
}

type HttpResponse struct {
	protocol   string
	code       int
	status     string
	date       string
	server     string
	modified   string
	length     int64
	ctype      string
	connection string
	body       []byte
}

var MIMETYPES = map[string]string{
	// Text
	"html": "text/html",
	"htm":  "text/html",
	"txt":  "text/plain",
	"md":   "text/markdown",
	"css":  "text/css",
	"csv":  "text/csv",
	"ics":  "text/calendar",
	"xml":  "text/xml",

	// Data
	"json": "application/json",
	"yaml": "application/yaml",
	"yml":  "application/yaml",
	"pdf":  "application/pdf",
	"zip":  "application/zip",
	"gz":   "application/gzip",

	// Images
	"png":  "image/png",
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"gif":  "image/gif",
	"webp": "image/webp",
	"svg":  "image/svg+xml",
	"ico":  "image/x-icon",

	// Audio/Video
	"mp3":  "audio/mpeg",
	"ogg":  "audio/ogg",
	"mp4":  "video/mp4",
	"webm": "video/webm",

	// Fonts
	"woff":  "font/woff",
	"woff2": "font/woff2",
	"ttf":   "font/ttf",
}