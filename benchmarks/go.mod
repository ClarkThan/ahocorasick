module github.com/ClarkThan/ahocorasick/benchmarks

go 1.25.4

replace github.com/ClarkThan/ahocorasick => ../

require (
	github.com/BobuSumisu/aho-corasick v1.0.4-0.20250611112625-b4b5728e36fc
	github.com/ClarkThan/ahocorasick v0.2.0
	github.com/anknown/ahocorasick v0.0.0-20190904063843-d75dbd5169c0
	github.com/china-tjj/ahocorasick v1.1.0
	github.com/cloudflare/ahocorasick v0.0.0-20240916140611-054963ec9396
	github.com/coregx/ahocorasick v0.3.1
	github.com/eugene-fedorenko/ahocorasick v0.0.0
	github.com/gansidui/ahocorasick v0.0.0-20240803071437-46b755256eda
	github.com/petar-dambovaliev/aho-corasick v0.0.0-20250424160509-463d218d4745
	github.com/rrethy/ahocorasick v1.0.1-0.20241129155417-08c7d453a072
)

require github.com/anknown/darts v0.0.0-20151216065714-83ff685239e6 // indirect

replace github.com/eugene-fedorenko/ahocorasick => github.com/iohub/ahocorasick v0.0.0-20260804033851-d508c65566d6
