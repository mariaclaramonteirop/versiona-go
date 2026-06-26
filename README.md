# Versiona Go

Ferramenta de controle de versão local, executada por linha de comando e inspirada nos conceitos fundamentais do Git.

O **Versiona Go** será uma reimplementação, em Go, do projeto `versiona-php`,
criado inicialmente em PHP para estudar
arquitetura de aplicações CLI, manipulação de arquivos e os mecanismos básicos
de um sistema de controle de versão.

> **Status:** planejado. A implementação em Go começará após a consolidação da
> versão PHP.

## Objetivo

O projeto tem como objetivo reproduzir, de maneira didática, operações
essenciais de controle de versão:

- inicializar um repositório local;
- selecionar arquivos para uma nova versão;
- registrar snapshots do projeto;
- consultar o histórico de versões;
- identificar alterações no diretório de trabalho;
- restaurar versões anteriores.

O Versiona não pretende substituir o Git. Seu propósito é tornar visíveis os
conceitos internos que ferramentas de controle de versão normalmente abstraem.

## Relação com o versiona-php

O `versiona-php` será a primeira implementação do projeto e funcionará como
referência funcional e arquitetural para o `versiona-go`.

A versão PHP prioriza aprendizado, desenho da arquitetura e manipulação de
arquivos. A versão Go será construída posteriormente para recriar o mesmo
comportamento, avaliar decisões tomadas na primeira implementação e explorar
características próprias do ecossistema Go.

| Aspecto | versiona-php | versiona-go |
|---|---|---|
| Linguagem | PHP | Go |
| Momento do projeto | Primeira implementação | Reimplementação posterior |
| Foco principal | Aprendizado, arquitetura e arquivos | Performance, CLI e distribuição |
| Execução | Interpretador PHP | Binário executável |
| Distribuição | Código-fonte e ambiente PHP | Binário por sistema operacional |
| Organização | Classes e módulos PHP | Pacotes, structs e interfaces Go |
| Concorrência | Não prioritária | Poderá ser avaliada em operações de I/O |
| Papel no estudo | Definir e validar o comportamento | Comparar abordagens e otimizar |

## Tecnologias planejadas

- **Go** — linguagem principal;
- **biblioteca padrão do Go** — arquivos, diretórios, hashes, JSON e CLI;
- **GitHub Actions** — testes, builds e releases futuras;
- **GoReleaser** — possível automação de binários multiplataforma;
- **Markdown** — documentação técnica.

Bibliotecas externas para CLI poderão ser avaliadas durante a implementação,
mas a preferência inicial é compreender e usar a biblioteca padrão antes de
adicionar dependências.

## Conceito principal

Cada projeto versionado terá um diretório oculto chamado `.versiona`. Ele
armazenará os metadados necessários para representar o estado do repositório,
o índice de arquivos preparados e o histórico de commits.

O fluxo básico será:

```text
arquivos do projeto
       |
       v
 versiona add
       |
       v
 índice (staging)
       |
       v
 versiona commit
       |
       v
 snapshot persistido no histórico
```

Um commit deverá representar um snapshot dos arquivos adicionados, acompanhado
de metadados como identificador, mensagem e data de criação.

## Estrutura interna da pasta `.versiona`

A estrutura abaixo é uma proposta inicial e poderá evoluir durante a
implementação:

```text
.versiona/
├── HEAD
├── config.json
├── index.json
├── commits/
│   └── <commit-id>.json
├── objects/
│   └── <hash>
└── refs/
    └── main
```

| Caminho | Responsabilidade |
|---|---|
| `HEAD` | Apontar para a referência ou commit atual |
| `config.json` | Guardar configurações locais do repositório |
| `index.json` | Registrar arquivos preparados pelo comando `add` |
| `commits/` | Armazenar metadados de cada commit |
| `objects/` | Armazenar o conteúdo versionado identificado por hash |
| `refs/main` | Apontar para o commit mais recente da linha principal |

## Comandos planejados

```bash
versiona init
versiona add <arquivo|diretório>
versiona commit -m "mensagem"
versiona log
versiona status
versiona checkout <commit-id>
versiona help
```

Consulte [docs/COMANDOS.md](docs/COMANDOS.md) para a especificação inicial de
cada comando.

## Objetivos técnicos da versão Go

- produzir um executável independente do interpretador;
- estruturar a aplicação com pacotes pequenos e responsabilidades claras;
- aplicar tratamento explícito de erros;
- trabalhar com caminhos de forma portável;
- reduzir o custo de leitura, comparação e cópia de arquivos;
- usar hashes para identificar conteúdo e commits;
- criar testes unitários e de integração para os comandos;
- gerar builds para Windows, Linux e macOS;
- comparar legibilidade, desempenho e distribuição com a versão PHP;
- manter compatibilidade conceitual e, quando viável, de dados com o
  `versiona-php`.

## Funcionalidades futuras

- branches;
- tags;
- diff entre arquivos e commits;
- merge;
- arquivos ignorados por meio de `.versionaignore`;
- aliases de comandos;
- compactação e deduplicação de objetos;
- recuperação de arquivos individuais;
- importação ou compatibilidade de repositórios criados pelo `versiona-php`;
- assinatura e verificação de commits;
- interface interativa opcional.

## Documentação

- [Fases de desenvolvimento](docs/FASES.md)
- [Arquitetura proposta](docs/ARQUITETURA.md)
- [Comandos planejados](docs/COMANDOS.md)

## Estado do projeto

O Versiona Go possui uma estrutura inicial de aplicação Go com:

- módulo Go configurado;
- ponto de entrada em `cmd/versiona`;
- camada simples de CLI em `internal/cli`;
- comandos iniciais em `internal/commands`;
- modelos base em `internal/core`;
- utilitário de hash em `internal/utils`;
- testes unitários iniciais.

Os comandos de versionamento ainda serão implementados nas próximas fases. Hoje,
o comando abaixo já deve executar a ajuda da CLI:

```bash
go run ./cmd/versiona help
```
