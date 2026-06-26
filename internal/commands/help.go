package commands

import (
	"fmt"
	"io"
)

func Help(out io.Writer) {
	fmt.Fprint(out, `Uso:
  versiona <comando> [argumentos] [opcoes]

Comandos:
  init       Inicializa um repositorio
  add        Prepara arquivos para commit
  commit     Registra um snapshot
  log        Exibe o historico
  status     Exibe alteracoes do projeto
  checkout   Restaura um commit
  help       Exibe ajuda

Opcoes:
  -h, --help     Exibe ajuda
  --version      Exibe a versao
`)
}
