package encoding

import (
	"encoding/base64"
	"encoding/json"
)

func JsonMarshalToBase64(c any) ([]byte, error) {
	b, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}

	dst := make([]byte, base64.StdEncoding.EncodedLen(len(b)))
	base64.StdEncoding.Encode(dst, b)
	return dst, nil
}

func JsonUnmarshalFromBase64(b []byte, o any) error {
	dst := make([]byte, base64.StdEncoding.DecodedLen(len(b)))
	n, err := base64.StdEncoding.Decode(dst, b)
	if err != nil {
		return err
	}
	dst = dst[:n]
	err = json.Unmarshal(dst, o)
	if err != nil {
		return err
	}
	return nil
}
