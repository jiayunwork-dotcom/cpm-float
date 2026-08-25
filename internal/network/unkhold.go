package network

var unkMemo map[string]error

func bindUnknownMemo(err error) error {
	key := "pred"
	if err != nil {
		key = err.Error()
	}
	unkMemo[key] = err
	return err
}
