# Bibliotecas de mídia

As imagens e os arquivos que o site usa: o que é enviado aqui é escolhido nos
campos de imagens e de arquivos dos outros registros (a capa de uma página,
as fotos de uma galeria…).

![A biblioteca de mídia](images/listing.png)

- **Carregar arquivos**: arraste os arquivos para a área no topo, ou
  escolha-os.
- **Pastas** mantêm os arquivos em ordem; um arquivo pode ser movido entre
  elas.
- Uma imagem pode ser **cortada** nos tamanhos que o site usa, no detalhe
  dela.
- Um arquivo em uso por um registro não pode ser excluído até ser trocado
  lá.

## Verificação e SVG

Todo arquivo é **verificado** no navegador antes de enviar — um arquivo
recusado nem sai da máquina, e o motivo é dito — e de novo no servidor, que
nunca confia no navegador. Um pacote (`.zip`, `.tar`) é aberto e cada arquivo
dele verificado; um tamanho fora dos limites é recusado.

Um **SVG** é aceito quando não tem script, eventos (`onload`, `onclick`…),
`foreignObject`, animações, referências externas, DOCTYPE nem entidades, e
cabe nos limites (de tamanho, de elementos, de profundidade, de pixels).
Passando, é **regravado** limpo e servido com cabeçalhos que impedem qualquer
script nele.

## No editor de texto

No painel de imagem do editor de um texto (de uma página, de uma postagem), a
aba **Biblioteca do site** lista as imagens daqui, com a pesquisa; uma imagem
enviada pelo painel vem para cá, verificada do mesmo jeito.
