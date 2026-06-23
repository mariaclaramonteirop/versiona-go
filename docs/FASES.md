# Fases de desenvolvimento

Este documento organiza a implementação planejada do Versiona Go. As caixas de
seleção devem ser atualizadas conforme o desenvolvimento avançar.

## Fase 1: preparação do projeto Go

- [ ] Inicializar o módulo com `go mod init`
- [ ] Criar a estrutura inicial de diretórios
- [ ] Configurar o ponto de entrada em `cmd/versiona`
- [ ] Definir convenções de erros e saída no terminal
- [ ] Configurar formatação e análise estática
- [ ] Preparar a estrutura de testes
- [ ] Validar execução inicial da CLI

Resultado esperado:

```bash
go run ./cmd/versiona help
```

## Fase 2: recriar comando `init`

- [ ] Detectar o diretório de trabalho
- [ ] Impedir inicialização duplicada
- [ ] Criar a pasta `.versiona`
- [ ] Criar arquivos e subdiretórios internos
- [ ] Gravar a configuração inicial
- [ ] Definir a referência principal e o `HEAD`
- [ ] Adicionar testes unitários e de integração

Resultado esperado:

```bash
versiona init
```

## Fase 3: recriar comando `add`

- [ ] Aceitar arquivos e diretórios
- [ ] Normalizar caminhos relativos
- [ ] Validar a existência dos caminhos
- [ ] Ignorar o diretório `.versiona`
- [ ] Calcular o hash do conteúdo
- [ ] Armazenar objetos quando necessário
- [ ] Atualizar o índice de forma segura
- [ ] Evitar entradas duplicadas
- [ ] Adicionar testes unitários e de integração

Resultado esperado:

```bash
versiona add README.md
versiona add .
```

## Fase 4: recriar comando `commit`

- [ ] Exigir uma mensagem de commit
- [ ] Verificar se o índice contém alterações
- [ ] Gerar o identificador do commit
- [ ] Registrar data, mensagem e commit pai
- [ ] Persistir o snapshot
- [ ] Atualizar a referência atual
- [ ] Limpar ou sincronizar o índice
- [ ] Garantir gravação consistente em caso de erro
- [ ] Adicionar testes unitários e de integração

Resultado esperado:

```bash
versiona commit -m "Adiciona documentação inicial"
```

## Fase 5: recriar comando `log`

- [ ] Ler o commit apontado pela referência atual
- [ ] Percorrer a cadeia de commits pais
- [ ] Exibir identificador, data e mensagem
- [ ] Tratar repositórios sem commits
- [ ] Definir uma saída estável e legível
- [ ] Adicionar testes unitários e de integração

Resultado esperado:

```bash
versiona log
```

## Fase 6: recriar comando `status`

- [ ] Comparar diretório de trabalho, índice e último commit
- [ ] Identificar arquivos novos
- [ ] Identificar arquivos modificados
- [ ] Identificar arquivos removidos
- [ ] Separar alterações preparadas e não preparadas
- [ ] Tratar repositórios sem commits
- [ ] Adicionar testes unitários e de integração

Resultado esperado:

```bash
versiona status
```

## Fase 7: recriar comando `checkout`

- [ ] Localizar o commit solicitado
- [ ] Validar o snapshot antes da restauração
- [ ] Detectar alterações locais que seriam sobrescritas
- [ ] Restaurar os arquivos do snapshot
- [ ] Remover arquivos rastreados ausentes no snapshot
- [ ] Atualizar `HEAD`, referência e índice conforme a estratégia definida
- [ ] Tratar falhas sem deixar o projeto em estado parcial
- [ ] Adicionar testes unitários e de integração

Resultado esperado:

```bash
versiona checkout <commit-id>
```

## Fase 8: geração de binário

- [ ] Gerar binário local com `go build`
- [ ] Definir nome e informações de versão
- [ ] Testar execução fora do diretório do código-fonte
- [ ] Gerar builds para Windows, Linux e macOS
- [ ] Documentar instalação e atualização
- [ ] Avaliar GoReleaser
- [ ] Validar os binários em ambientes limpos

Exemplo:

```bash
go build -o versiona ./cmd/versiona
```

## Fase 9: releases e melhorias

- [ ] Definir versionamento semântico
- [ ] Criar changelog
- [ ] Configurar pipeline de testes
- [ ] Automatizar builds de release
- [ ] Publicar checksums dos binários
- [ ] Medir desempenho e uso de memória
- [ ] Comparar resultados com o `versiona-php`
- [ ] Revisar compatibilidade entre as implementações
- [ ] Priorizar funcionalidades futuras
- [ ] Publicar a primeira versão estável

