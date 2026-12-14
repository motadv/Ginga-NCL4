<?xml version="1.0" encoding="UTF-8"?>
<!-- Slide 05. The distributed architecture: Player, MQTT broker and Engine.
     main.ncl reuses the context "slide" through refer and navigates by its port pPage, the title
     (A.3.12 pp.138-139). Text is text/plain styled by the descriptors of estilo.ncl (A.3.7 pp.121-123 Table A.21);
     each media's bounds places it (A.3.6 p.119). -->
<ncl id="s05Doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <descriptorBase>
            <importBase alias="est" documentURI="estilo.ncl" />
        </descriptorBase>
    </head>
    <body>
        <context id="slide">
            <port id="pPage" component="s05Titulo" />
            <port id="pDiagrama" component="s05Diagrama" />
            <port id="pCartao1" component="s05Cartao1" />
            <port id="pCartao2" component="s05Cartao2" />
            <port id="pCartao3" component="s05Cartao3" />
            <media id="s05Titulo" src="texto/05-titulo.txt" descriptor="est#dTitulo">
                <property name="bounds" value="6%,22.5%,88%,8%" />
            </media>
            <media id="s05Diagrama" src="media/05-arquitetura.svg" descriptor="est#dFigura">
                <property name="bounds" value="5%,31%,90%,44%" />
            </media>
            <media id="s05Cartao1" src="texto/05-cartao1.txt" descriptor="est#dCartao">
                <property name="bounds" value="5%,77%,28.5%,16%" />
            </media>
            <media id="s05Cartao2" src="texto/05-cartao2.txt" descriptor="est#dCartao">
                <property name="bounds" value="35.75%,77%,28.5%,16%" />
            </media>
            <media id="s05Cartao3" src="texto/05-cartao3.txt" descriptor="est#dCartao">
                <property name="bounds" value="66.5%,77%,28.5%,16%" />
            </media>
        </context>
    </body>
</ncl>
