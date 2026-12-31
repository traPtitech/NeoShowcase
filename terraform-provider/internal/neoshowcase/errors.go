package neoshowcase

import "connectrpc.com/connect/v2"

func IsNotFound(err error) bool {
	return connect.CodeOf(err) == connect.CodeNotFound
}
