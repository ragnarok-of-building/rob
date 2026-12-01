<div align="center">

**Português** · [English](README.en.md)

<img src="docs/img/icon.png" width="96" alt="">

# Ragnarok of Building

**Monte sua build de Ragnarok Online LATAM, veja o dano e descubra o que melhorar.**

[![Testes](https://img.shields.io/github/actions/workflow/status/ragnarok-of-building/rob/ci.yml?branch=main&label=testes)](../../actions)
[![Licença MIT](https://img.shields.io/badge/licen%C3%A7a-MIT-lightgrey)](LICENSE)

## [▶️ Abrir o simulador](https://ragnarok-of-building.github.io/rob/)

Roda no navegador, sem instalar nada · em português, inglês e espanhol

</div>

![Tela de equipamentos](docs/img/equipamento.png)

## O que ele faz

- **Build completa:** atributos, talentos, árvore de habilidades, equipamentos, cartas, encantamentos, opções aleatórias, refino, grau, sombras, visuais (com as pedras de visual, inclusive as Dual na capa), munição e pet. Passe o mouse num item equipado para ver suas cartas, encantamentos e opções aleatórias.
- **Dano contra qualquer monstro do catálogo:** normal, crítico, chance de acerto, usos para matar e DPS, com a tabela das suas habilidades. O Resumo mostra a raça, o elemento e o tamanho do alvo, a conjuração fixa da habilidade e quanto falta para zerá-la, e uma grade com o dano de cada elemento de ataque (um clique troca o elemento, como um conversor).
- **Autoconjurações:** as habilidades que os equipamentos conjuram ao usar outra entram no dano por uso, numa barra separada.
- **Importa replay (`.rrf`):** lê o personagem gravado e resume o dano da gravação, com média, mínimo, máximo e maior crítico de cada habilidade.
- **Otimizador:** testa itens, cartas e encantamentos e mostra o ganho de cada troca.
- **Otimizar atributos:** distribui os pontos de atributo (só os que sobram ou todos de novo), com travas e mínimos por atributo, e pode manter a conjuração variável, o ASPD e as imunidades.
- **Melhor item, Melhor carta e Melhores BAs:** ordenam as opções de uma posição, contando conjuntos; o Melhores BAs testa as opções aleatórias de um item, sozinhas e em pares, com as listas do LATAM.
- **Escolha o objetivo:** todas essas buscas ordenam por dano, defesa, HP máximo, crítico, dano crítico, ASPD ou tempo de conjuração (variável, fixa e pós-conjuração).
- **Comparações:** o botão ↔ de cada slot do equipamento compara outra peça ali mesmo, várias de uma vez, com o dano atual → novo no Resumo e o ganho de cada peça; também itens lado a lado, conjuntos (com cartas) e distribuições de talentos.
- **De onde vem cada redução:** a dica de Conj. var. na janela de atributos (Alt+A) lista cada fonte das reduções de conjuração e de pós-conjuração.
- **Compartilhar:** link ou código para mandar a um amigo.
- **Dados do LATAM:** itens, textos, habilidades e ícones (itens, habilidades e classes) vêm do cliente LATAM, atualizado com o patch de 24/11/2026.

| Cálculo de dano | Comparar uma peça (dano atual → novo) |
|---|---|
| ![Cálculo de dano](docs/img/calculos.png) | ![Comparar equipamento](docs/img/comparar-equipamento.png) |
| **Otimizar atributos** | **Melhores BAs** |
| ![Otimizar atributos](docs/img/otimizar-atributos.png) | ![Melhores BAs](docs/img/melhores-bas.png) |

<details>
<summary>Mais telas: dica do item equipado, comparar talentos, árvore de habilidades</summary>

![Dica do item equipado](docs/img/dica-item.png)
![Comparar talentos](docs/img/comparar-talentos.png)
![Árvore de habilidades](docs/img/habilidades.png)

</details>

As telas estão no tema escuro, o padrão; o tema claro fica nas Configurações.

## Como usar

1. Abra **[ragnarok-of-building.github.io/rob/](https://ragnarok-of-building.github.io/rob/)** no Chrome, Edge ou Firefox, de preferência no computador.
2. Escolha sua classe ou clique em **Importar replay**.

Não precisa instalar nada nem ter o jogo. Os builds ficam guardados neste navegador; para levá-los a outro, use **Builds salvos (Alt+C) → Exportar** e depois **Importar** no outro. Para mandar um build a alguém, use **Compartilhar → Link**. Aperte **Alt+H** para ver os atalhos.

> **Usava o programa para Windows?** Ele foi descontinuado: as novidades agora saem só no site. Para trazer seus builds, abra **Builds salvos (Alt+C) → Importar** no site e escolha o `builds.json` que fica na pasta do programa.

## O dano confere com o jogo?

As fórmulas vêm do latam-ro-calc, do bROWiki e do rAthena, e são conferidas com replays do servidor LATAM. Já batem com a gravação, por exemplo:

- **Engenheiro:** Laser Triplo e Explosão de Faíscas a menos de 0,5%, com Avanço Sísmico.
- **Guerrilheiro:** dano (Vigília Noturna, Mira Focalizada) e HP/SP máximos em 21 replays dos níveis 201 a 227.
- **Inquisidor:** as quatro habilidades dentro do mínimo~máximo calculado.

Outras habilidades ainda precisam de mais dados. É uma versão **beta**.

Achou um dano errado? [Abra uma issue](../../issues) com o **replay (`.rrf`)** e um print dos **atributos (Alt+A)** com os talentos.

## Novidades

**27/11 a 01/12/2026**

- Otimizar atributos, Melhores BAs e novos objetivos em todas as listas de "melhor".
- Cálculo cerca de 4× mais rápido, com os mesmos resultados.
- DPS e tempos do ataque no Resumo; conjuração fixa e o que falta para zerá-la.
- Grade de elementos de ataque; raça, elemento e tamanho do alvo no Resumo.
- Autoconjurações dos itens no dano por uso; descrições de itens que citam várias habilidades agora contam para todas.
- Catálogo do patch de 24/11/2026 (visuais de Natal, coroas e botas do Bem e do Mal) e fórmulas do latam-ro-calc 0.1.235.
- Linha do Ferreiro: Laser Triplo e Espinhos Furiosos com a chance de crítico inteira e metade do dano crítico; Força Violenta, Força Violentíssima, Manejo Perfeito e Amplificar Poder; Adrenalina Pura com velocidade de ataque; Avanço por nível e Sismo no alvo.
- Guerrilheiro: Vigília Noturna ignora DEF com Metralhadora; Mira Focalizada e pontos de foco lidos do replay; [Visual] Homem de Neve; HP/SP base medidos no jogo.
- Esferas Espirituais como ATK de maestria (Inquisidor começa com 15); Escudo Automatron sem os módulos de habilidade.
- Ícones das classes; pergunta antes de salvar por cima de um build com o mesmo nome.
- Aba **Sobre**, com o projeto, os créditos e o apoio no Ko-fi.

## Para quem programa

Feito em Go, com [Gio](https://gioui.org), compilado para WebAssembly e publicado no GitHub Pages. Como compilar, importar os dados, regenerar as fórmulas e publicar uma versão: [docs/DESENVOLVIMENTO.md](docs/DESENVOLVIMENTO.md) (em inglês).

## Quem contribuiu

- **[edudebortoli](https://github.com/edudebortoli)**: versão para Linux e o pacote AppImage ([PR #2](../../pull/2)).

Quer ajudar? Issues e pull requests são bem-vindos.

## Apoie

O simulador é gratuito e nada fica bloqueado. Se ele te ajudou, dá para apoiar no **[Ko-fi](https://ko-fi.com/loonguinho)** (cartão ou PayPal, de qualquer país).

## Créditos

- **[latam-ro-calc](https://github.com/adsonpleal/latam-ro-calc)** e **[rrfparser](https://github.com/adsonpleal/rrfparser)**, de Adson Leal (MIT): fórmulas e monstros do LATAM, e referência do formato de replay.
- **[bROWiki](https://browiki.org)**: tabelas das habilidades, usadas para conferir as fórmulas.
- **[rAthena](https://github.com/rathena/rathena)** (GPL-3.0): tabelas de classes, itens e monstros.
- **[Divine Pride](https://www.divine-pride.net)**: atributos de alguns monstros.

O que vem de cada fonte está detalhado em [docs/DESENVOLVIMENTO.md](docs/DESENVOLVIMENTO.md#credits).

## Licença

O código está sob a [licença MIT](LICENSE). Os dados e as imagens do jogo não fazem parte dela: Ragnarok Online é © Gravity Co., Ltd. Este é um projeto de fãs, sem ligação com a Gravity.
