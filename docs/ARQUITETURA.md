# Arquitetura proposta

Este documento descreve uma arquitetura inicial para o Versiona Go. Ela serve
como direção para a implementação e poderá ser ajustada quando os requisitos
forem validados na versão PHP.

## Princípios

- comandos devem coordenar o fluxo, não concentrar regras de negócio;
- operações de versionamento devem permanecer independentes da interface CLI;
- acesso a arquivos deve ser centralizado e testável;
- erros devem preservar contexto e chegar ao usuário com mensagens claras;
- formatos persistidos na pasta `.versiona` devem ser explícitos e
  versionáveis;
- pacotes internos não devem depender do pacote de entrada da aplicação.

## Estrutura sugerida de pastas

```text
versiona-go/
├── cmd/
│   └── versiona/
│       └── main.go
├── internal/
│   ├── commands/
│   │   ├── init.go
│   │   ├── add.go
│   │   ├── commit.go
│   │   ├── log.go
│   │   ├── status.go
│   │   ├── checkout.go
│   │   └── help.go
│   ├── core/
│   │   ├── repository.go
│   │   ├── index.go
│   │   ├── commit.go
│   │   ├── object.go
│   │   └── status.go
│   └── utils/
│       ├── files.go
│       ├── hash.go
│       ├── paths.go
│       └── time.go
├── docs/
│   ├── FASES.md
│   ├── ARQUITETURA.md
│   └── COMANDOS.md
├── go.mod
└── README.md
```

Essa estrutura representa responsabilidades, não uma obrigação de criar um
arquivo para cada tipo desde o início. Os pacotes devem crescer apenas quando
houver comportamento real que justifique a separação.

## `cmd/versiona`

Contém o ponto de entrada do executável.

Responsabilidades:

- receber os argumentos da linha de comando;
- selecionar o comando solicitado;
- configurar entrada, saída e saída de erros;
- converter falhas em mensagens e códigos de saída;
- encerrar a aplicação.

O ponto de entrada deve ser pequeno:

```go
func main() {
    // Configura dependências, executa a CLI e define o código de saída.
}
```

Regras de domínio e manipulação detalhada de arquivos não devem ficar nesse
pacote.

## `internal/commands`

Contém os casos de uso expostos pela CLI. Cada comando valida seus argumentos,
coordena serviços do núcleo e apresenta o resultado.

Exemplo conceitual:

```go
type CommitCommand struct {
    Repository *core.Repository
}

func (c CommitCommand) Run(message string) error {
    // Valida a entrada e coordena a criação do commit.
    return nil
}
```

Responsabilidades:

- validar opções específicas do comando;
- chamar operações de `internal/core`;
- transformar resultados em uma saída apropriada;
- não duplicar regras de persistência ou comparação.

## `internal/core`

Concentra o modelo e as regras de controle de versão.

Responsabilidades:

- localizar, criar e abrir repositórios;
- gerenciar o índice;
- criar e carregar commits;
- armazenar e recuperar objetos;
- comparar estados;
- restaurar snapshots;
- proteger invariantes dos dados.

Esse pacote deve poder ser usado por outra interface no futuro, sem depender
diretamente de argumentos de terminal.

## `internal/utils`

Contém funções auxiliares pequenas e genéricas, quando elas não pertencem
claramente ao domínio.

Exemplos:

- leitura e gravação atômica de arquivos;
- normalização e validação de caminhos;
- cálculo de hash;
- abstração de data e hora para testes.

O pacote não deve se tornar um agrupamento de regras desconectadas. Uma função
que conhece commits, índices ou repositórios provavelmente pertence a
`internal/core`.

## Structs principais

As definições abaixo são referências conceituais. Campos e tipos finais serão
decididos durante a implementação.

### Repository

Representa um repositório Versiona e seus caminhos internos.

```go
type Repository struct {
    RootDir    string
    VersionDir string
    Head       string
}
```

### Index

Representa os arquivos preparados para o próximo commit.

```go
type Index struct {
    Entries map[string]IndexEntry
}

type IndexEntry struct {
    Path string
    Hash string
    Size int64
}
```

### Commit

Representa os metadados e o snapshot de uma versão.

```go
type Commit struct {
    ID        string
    ParentID  string
    Message   string
    CreatedAt time.Time
    Files     map[string]string
}
```

O mapa `Files` relaciona o caminho de cada arquivo ao hash de seu objeto.

### Object

Representa conteúdo persistido e identificado por hash.

```go
type Object struct {
    Hash string
    Data []byte
}
```

Na implementação, talvez não seja necessário manter todo o conteúdo em memória.
A API deverá permitir leitura e gravação eficientes.

### FileStatus

Representa o estado de um arquivo na comparação entre trabalho, índice e
último commit.

```go
type FileStatus struct {
    Path    string
    State   string
    Staged  bool
}
```

Estados poderão incluir `untracked`, `added`, `modified` e `deleted`.

## Fluxo dos comandos

Fluxo geral:

```text
usuário
  |
  v
cmd/versiona
  |
  v
internal/commands
  |
  v
internal/core
  |
  v
sistema de arquivos / .versiona
```

### `init`

```text
validar diretório
  -> verificar repositório existente
  -> criar estrutura .versiona
  -> gravar configuração inicial
```

### `add`

```text
resolver caminhos
  -> ler arquivos
  -> calcular hashes
  -> persistir objetos
  -> atualizar índice
```

### `commit`

```text
carregar índice
  -> validar alterações
  -> montar snapshot
  -> gerar ID
  -> persistir commit
  -> atualizar referência
```

### `log`

```text
ler referência atual
  -> carregar commit
  -> seguir ParentID
  -> formatar histórico
```

### `status`

```text
ler último commit + índice + diretório de trabalho
  -> comparar hashes e caminhos
  -> classificar alterações
  -> exibir resultado
```

### `checkout`

```text
localizar commit
  -> validar conflitos locais
  -> carregar objetos
  -> restaurar snapshot
  -> atualizar estado do repositório
```

## Persistência e consistência

Arquivos de metadados poderão usar JSON na primeira versão por ser legível e
simples de inspecionar. Conteúdo versionado deve ser armazenado por hash para
permitir deduplicação.

Gravações que alteram referências ou índices devem usar uma estratégia segura:

```text
gravar arquivo temporário
  -> sincronizar e validar
  -> substituir arquivo de destino
```

O `checkout` exige cuidado adicional, pois altera arquivos do usuário. Antes de
escrever, o comando deverá validar todos os objetos necessários e detectar
alterações locais que seriam perdidas.

## Comparação com a arquitetura PHP

| Responsabilidade | Abordagem esperada em PHP | Abordagem proposta em Go |
|---|---|---|
| Entrada da aplicação | Script executável ou arquivo principal | `cmd/versiona/main.go` |
| Organização | Namespaces e classes | Pacotes e structs |
| Casos de uso | Classes de comando | Pacote `internal/commands` |
| Regras de domínio | Serviços e entidades | Pacote `internal/core` |
| Dependências | Composer e autoload | Módulos Go |
| Erros | Exceções | Valores `error` com contexto |
| Contratos | Interfaces PHP | Interfaces Go pequenas e locais ao consumidor |
| Distribuição | Runtime PHP necessário | Binário compilado |
| Testes | Framework de testes PHP | Pacote padrão `testing` |
| I/O | Funções e streams PHP | Pacotes `os`, `io` e `path/filepath` |

A reimplementação não deve traduzir classes PHP mecanicamente para structs Go.
O comportamento deve permanecer equivalente, mas a arquitetura deve respeitar
as convenções e os recursos naturais de cada linguagem.
