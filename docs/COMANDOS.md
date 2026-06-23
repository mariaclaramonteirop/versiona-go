# Comandos planejados

Esta é a especificação inicial da interface de linha de comando do Versiona Go.
Os exemplos descrevem o comportamento desejado; nenhum comando está
implementado ainda.

## Sintaxe geral

```bash
versiona <comando> [argumentos] [opções]
```

Convenções planejadas:

- mensagens normais serão escritas na saída padrão;
- erros serão escritos na saída de erros;
- sucesso retornará código `0`;
- argumentos inválidos ou falhas retornarão código diferente de `0`;
- caminhos serão interpretados em relação ao diretório atual;
- comandos que dependem de um repositório procurarão a pasta `.versiona`.

## `versiona init`

Inicializa um repositório Versiona no diretório atual.

```bash
versiona init
```

Comportamento planejado:

1. verificar se o diretório já pertence a um repositório;
2. criar a estrutura `.versiona`;
3. criar o índice vazio;
4. configurar a referência principal;
5. informar o caminho inicializado.

Exemplo de saída:

```text
Repositório Versiona inicializado em /projetos/exemplo/.versiona
```

Executar o comando em um repositório já inicializado não deve apagar ou
recriar dados existentes.

## `versiona add`

Adiciona arquivos ao índice que formará o próximo commit.

```bash
versiona add <arquivo|diretório> [...]
```

Exemplos:

```bash
versiona add README.md
versiona add src/main.go docs/
versiona add .
```

Comportamento planejado:

- aceitar um ou mais caminhos;
- percorrer diretórios recursivamente;
- ignorar o conteúdo de `.versiona`;
- calcular o hash de cada arquivo;
- persistir o conteúdo necessário;
- atualizar entradas existentes no índice;
- informar caminhos inexistentes ou inacessíveis.

O comando `add` prepara o estado atual do arquivo. Alterações feitas depois
disso deverão ser adicionadas novamente antes do commit.

## `versiona commit`

Registra um snapshot dos arquivos presentes no índice.

```bash
versiona commit -m "mensagem do commit"
```

Exemplo:

```bash
versiona commit -m "Adiciona documentação inicial"
```

Comportamento planejado:

- exigir uma mensagem não vazia;
- recusar um commit sem alterações preparadas;
- registrar o commit pai, quando existir;
- registrar data e hora;
- gerar um identificador baseado no conteúdo e nos metadados;
- atualizar a referência atual.

Exemplo de saída:

```text
Commit 4fa81c2 criado: Adiciona documentação inicial
```

Opções inicialmente previstas:

```text
-m, --message <texto>   Define a mensagem do commit
```

## `versiona log`

Exibe o histórico de commits, do mais recente para o mais antigo.

```bash
versiona log
```

Exemplo de saída:

```text
commit 4fa81c2
Data: 2026-06-23T20:00:00-03:00

    Adiciona documentação inicial
```

Comportamento planejado:

- iniciar no commit atual;
- percorrer os commits pais;
- mostrar identificador, data e mensagem;
- informar claramente quando não houver commits.

Opções futuras poderão permitir saída resumida, limite de resultados e formato
estruturado.

## `versiona status`

Mostra a situação do diretório de trabalho e do índice.

```bash
versiona status
```

Exemplo de saída:

```text
Alterações preparadas:
  adicionado: README.md

Alterações não preparadas:
  modificado: internal/core/repository.go

Arquivos não rastreados:
  notes.txt
```

Comportamento planejado:

- comparar o último commit com o índice;
- comparar o índice com os arquivos atuais;
- listar arquivos adicionados, modificados e removidos;
- separar alterações preparadas das não preparadas;
- listar arquivos ainda não rastreados.

O comando não deve modificar o repositório.

## `versiona checkout`

Restaura os arquivos de um commit.

```bash
versiona checkout <commit-id>
```

Exemplo:

```bash
versiona checkout 4fa81c2
```

Comportamento planejado:

- aceitar um identificador completo ou um prefixo não ambíguo;
- validar a existência do commit e de seus objetos;
- impedir perda silenciosa de alterações locais;
- restaurar os arquivos rastreados pelo snapshot;
- atualizar o estado atual do repositório conforme a estratégia definida.

Exemplo de erro:

```text
Erro: existem alterações locais que seriam sobrescritas pelo checkout.
```

A semântica de `HEAD` destacado, referências e retorno à linha principal será
definida antes da implementação dessa fase.

## `versiona help`

Exibe ajuda geral ou ajuda específica de um comando.

```bash
versiona help
versiona help commit
versiona commit --help
```

Exemplo de saída geral:

```text
Uso:
  versiona <comando> [argumentos] [opções]

Comandos:
  init       Inicializa um repositório
  add        Prepara arquivos para commit
  commit     Registra um snapshot
  log        Exibe o histórico
  status     Exibe alterações do projeto
  checkout   Restaura um commit
  help       Exibe ajuda
```

Também deverão ser reconhecidas as opções:

```bash
versiona --help
versiona -h
versiona --version
```

## Comandos futuros

Os comandos abaixo não fazem parte do escopo inicial:

```bash
versiona diff [<commit-a>] [<commit-b>]
versiona branch [<nome>]
versiona switch <branch>
versiona merge <branch>
versiona tag <nome> [<commit-id>]
versiona restore <arquivo>
versiona config <chave> <valor>
versiona gc
```

Possíveis responsabilidades:

| Comando | Objetivo |
|---|---|
| `diff` | Mostrar diferenças entre estados |
| `branch` | Criar e listar linhas de desenvolvimento |
| `switch` | Trocar a referência de trabalho |
| `merge` | Integrar históricos |
| `tag` | Nomear uma versão específica |
| `restore` | Recuperar arquivos sem trocar todo o snapshot |
| `config` | Ler e alterar configurações |
| `gc` | Remover ou compactar objetos não utilizados |

