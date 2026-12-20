package theme

import (
	"io/fs"
	"path"
	"strings"
)

const chatboxFolder = "chatbox"

func (l *packageLoader) loadChatbox() {
	if !l.present[chatboxFolder+"/"+skinMarkupFile] && !l.present[chatboxFolder+"/"+skinStyleFile] {
		return
	}
	files, err := fs.Sub(l.fsys, chatboxFolder)
	if err != nil {
		l.error(documentPos(chatboxFolder), err.Error())
		return
	}
	skin, problems := ReadSkin(files)
	l.pkg.Chatbox = skin
	l.addProblems(problems)
	for name := range skin.Files {
		if !chatboxMediaFile(name) {
			continue
		}
		l.readAsset(chatboxFolder+"/"+name, documentPos(name))
	}
}

func chatboxMediaFile(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".png", ".webp", ".gif", ".apng", ".avif", ".ttf", ".otf", ".woff", ".woff2":
		return true
	default:
		return false
	}
}
