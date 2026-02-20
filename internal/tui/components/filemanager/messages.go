package filemanager

// ChangeDirMsg is sent when a directory change occurs
type ChangeDirMsg struct{ newDir string }

func (d ChangeDirMsg) Cwd() string { return d.newDir }

// ErrMsg is sent when an error occurs
type ErrMsg struct{ err error }

func (e ErrMsg) Error() string { return e.err.Error() }
