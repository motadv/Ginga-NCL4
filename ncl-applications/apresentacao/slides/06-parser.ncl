<?xml version="1.0" encoding="UTF-8"?>
<!-- Slide 06. The Parser and its verification stages.
     main.ncl reuses the context "slide" through refer and navigates by its port pPage, the title
     (A.3.12 pp.138-139). Text is text/plain styled by the descriptors of estilo.ncl (A.3.7 pp.121-123 Table A.21);
     each media's bounds places it (A.3.6 p.119). -->
<ncl id="s06Doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <descriptorBase>
            <importBase alias="est" documentURI="estilo.ncl" />
        </descriptorBase>
    </head>
    <body>
        <context id="slide">
            <port id="pPage" component="s06Titulo" />
            <port id="pEtapas" component="s06Etapas" />
            <port id="pTerminal" component="s06Terminal" />
            <port id="pTopico1" component="s06Topico1" />
            <port id="pTexto1" component="s06Texto1" />
            <port id="pTopico2" component="s06Topico2" />
            <port id="pTexto2" component="s06Texto2" />
            <media id="s06Titulo" src="texto/06-titulo.txt" descriptor="est#dTitulo">
                <property name="bounds" value="6%,22.5%,88%,8%" />
            </media>
            <media id="s06Etapas" src="media/06-etapas.svg" descriptor="est#dFigura">
                <property name="bounds" value="5%,32%,90%,22%" />
            </media>
            <media id="s06Terminal" src="texto/06-terminal.txt" descriptor="est#dCodigo">
                <property name="bounds" value="5%,59%,90%,13%" />
            </media>
            <media id="s06Topico1" src="texto/06-topico1.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,77%,42%,5%" />
            </media>
            <media id="s06Texto1" src="texto/06-texto1.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,81.6%,42%,9%" />
            </media>
            <media id="s06Topico2" src="texto/06-topico2.txt" descriptor="est#dTopico">
                <property name="bounds" value="52%,77%,42%,5%" />
            </media>
            <media id="s06Texto2" src="texto/06-texto2.txt" descriptor="est#dTexto">
                <property name="bounds" value="52%,81.6%,42%,9%" />
            </media>
        </context>
    </body>
</ncl>
