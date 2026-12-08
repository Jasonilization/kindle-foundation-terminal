// Package bundle holds the offline archive and the fonts the terminal draws with.
package bundle

import "embed"

//go:embed catalog.json.gz
var Catalog []byte

//go:embed documents.json.gz
var Documents []byte

//go:embed articles.zip
var Articles []byte

//go:embed insignia
var Insignia embed.FS

//go:embed walls
var Walls embed.FS

//go:embed PublicSans-Regular.ttf
var Sans []byte

//go:embed PublicSans-Medium.ttf
var SansMed []byte

//go:embed PublicSans-SemiBold.ttf
var SansSemi []byte

//go:embed PublicSans-Bold.ttf
var SansBold []byte

//go:embed LiberationSerif-Regular.ttf
var Serif []byte

//go:embed LiberationSerif-Bold.ttf
var SerifBold []byte

//go:embed LiberationMono-Regular.ttf
var Mono []byte

//go:embed LiberationMono-Bold.ttf
var MonoBold []byte

//go:embed BarlowCondensed-Bold.ttf
var Display []byte
