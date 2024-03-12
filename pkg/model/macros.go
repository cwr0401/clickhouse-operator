package model

import (
	"encoding/xml"
)

type Macros struct {
	XMLName  xml.Name `xml:"macros"`
	Incl     string   `xml:"incl,attr"`
	Optional bool     `xml:"optional,attr"`
	Replace  string   `xml:"replace,attr"`
}
