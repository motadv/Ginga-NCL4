<?xml version="1.0" encoding="UTF-8"?>
<!-- Slide 02. What NCL is as a concept: declarative glue language separating structure from content,
     spatiotemporal synchronization, and interaction as temporal events via links (A.1, A.2 pp.94-96).
     main.ncl reuses the context "slide" through refer and navigates by its port pPage, the title
     (A.3.12 pp.138-139). Text is text/plain styled by the descriptors of estilo.ncl (A.3.7 pp.121-123 Table A.21);
     each media's bounds places it (A.3.6 p.119). -->
<ncl id="s02Doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <descriptorBase>
            <importBase alias="est" documentURI="estilo.ncl" />
        </descriptorBase>
    </head>
    <body>
        <context id="slide">
            <port id="pPage" component="s02Titulo" />
            <port id="pTopico1" component="s02Topico1" />
            <port id="pTexto1" component="s02Texto1" />
            <port id="pTopico2" component="s02Topico2" />
            <port id="pTexto2" component="s02Texto2" />
            <port id="pTopico3" component="s02Topico3" />
            <port id="pTexto3" component="s02Texto3" />
            <port id="pCola" component="s02Cola" />
            <port id="pExemplos" component="s02Exemplos" />
            <port id="pElo1" component="s02Elo1" />
            <port id="pElo2" component="s02Elo2" />
            <port id="pElo3" component="s02Elo3" />
            <media id="s02Titulo" src="texto/02-titulo.txt" descriptor="est#dTitulo">
                <property name="bounds" value="6%,22.5%,88%,8%" />
            </media>
            <media id="s02Topico1" src="texto/02-topico1.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,34%,42%,5%" />
            </media>
            <media id="s02Texto1" src="texto/02-texto1.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,38.6%,42%,13%" />
            </media>
            <media id="s02Topico2" src="texto/02-topico2.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,53.5%,42%,5%" />
            </media>
            <media id="s02Texto2" src="texto/02-texto2.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,58.1%,42%,13%" />
            </media>
            <media id="s02Topico3" src="texto/02-topico3.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,73%,42%,5%" />
            </media>
            <media id="s02Texto3" src="texto/02-texto3.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,77.6%,42%,13%" />
            </media>
            <media id="s02Cola" src="media/02-ncl-cola.svg" descriptor="est#dFigura">
                <property name="bounds" value="52%,32%,43%,28%" />
            </media>
            <media id="s02Exemplos" src="texto/02-exemplos.txt" descriptor="est#dNota">
                <property name="bounds" value="52%,60.5%,43%,4%" />
            </media>
            <media id="s02Elo1" src="texto/02-elo1.txt" descriptor="est#dCartao">
                <property name="bounds" value="52%,65.5%,43%,7.8%" />
            </media>
            <media id="s02Elo2" src="texto/02-elo2.txt" descriptor="est#dCartao">
                <property name="bounds" value="52%,74.8%,43%,7.8%" />
            </media>
            <media id="s02Elo3" src="texto/02-elo3.txt" descriptor="est#dCartao">
                <property name="bounds" value="52%,84.1%,43%,7.8%" />
            </media>
        </context>
    </body>
</ncl>
