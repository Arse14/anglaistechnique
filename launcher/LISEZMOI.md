# Lanceur Windows (AnglaisTechnique.exe)

Petit programme Go qui embarque l'appli (`index.html`), l'installe dans
`%LOCALAPPDATA%\AnglaisTechnique\` puis l'ouvre dans une fenêtre d'application
Edge (ou Chrome, sinon le navigateur par défaut). La progression est conservée.

Recompiler (depuis la racine du dépôt) :

    cp index.html launcher/app.html
    cd launcher
    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o ../AnglaisTechnique.exe .
