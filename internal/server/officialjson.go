package server

// Register the official contrib JSON codec. It keeps application/json as
// the public media type while encoding protobuf messages with the protobuf JSON
// mapping. Kratos v3 itself registers its stdlib JSON codec from the transport
// package; TestJSONCodecUsesProtoJSON guards that this registration wins.
import (
	_ "github.com/go-kratos/kratos/contrib/encoding/json/v3"
)
