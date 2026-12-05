## v0.7.0 (2026-12-05)

### Feat

- **cli**: instalação e atualização pelo PATH do usuário no Windows
- **install**: instala e troca o binário no Windows

### Fix

- **install**: compara caminhos resolvidos para achar o binário instalado
- **install**: expande só o ~ inicial ao procurar a pasta no PATH
- **config**: usa ~/Music como pasta padrão no Windows e no macOS
- **cli**: abre o navegador e abrevia caminhos no Windows
- **pathtpl**: aceita barra invertida, drive e nomes reservados no Windows
- **engine**: move o arquivo entre discos diferentes no Windows
- **download**: cancela o yt-dlp com CTRL_BREAK no Windows

## v0.6.0 (2026-10-25)

### Feat

- **tui**: quadro com as faixas baixando abaixo do log

## v0.5.0 (2026-10-25)

### Feat

- instalar no PATH e procurar atualizações

## v0.4.0 (2026-10-25)

### Feat

- **spotify**: web player como fonte padrão, API oficial opcional

## v0.3.0 (2026-10-25)

### Feat

- **spotify**: login com a conta (PKCE) para playlists completas

## v0.2.0 (2026-10-25)

### BREAKING CHANGE

- sem links abre a TUI; com links, baixa direto em texto
(as flags -y e --no-tui saíram).

### Feat

- **tui**: interface no estilo do deploy-tools

## v0.1.0 (2026-10-25)

### Feat

- downloader Spotify → YouTube Music com TUI
