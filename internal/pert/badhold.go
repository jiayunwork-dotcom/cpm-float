package pert

var tripleMemo map[string]error

func bindBadTriple(err error) error {
	key := "triple"
	if err != nil {
		key = err.Error()
	}
	tripleMemo[key] = err
	return err
}
