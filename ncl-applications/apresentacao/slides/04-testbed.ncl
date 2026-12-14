<?xml version="1.0" encoding="UTF-8"?>
<!-- Slide 04. The TV 3.0 Testbed shown at WebMedia (UFF + CEFET/RJ).
     main.ncl reuses the context "slide" through refer and navigates by its port pPage, the title
     (A.3.12 pp.138-139). Text is text/plain styled by the descriptors of estilo.ncl (A.3.7 pp.121-123 Table A.21);
     each media's bounds places it (A.3.6 p.119). -->
<ncl id="s04Doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <descriptorBase>
            <importBase alias="est" documentURI="estilo.ncl" />
        </descriptorBase>
    </head>
    <body>
        <context id="slide">
            <port id="pPage" component="s04Titulo" />
            <port id="pParceiros" component="s04Parceiros" />
            <port id="pTopico1" component="s04Topico1" />
            <port id="pTexto1" component="s04Texto1" />
            <port id="pTopico2" component="s04Topico2" />
            <port id="pTexto2" component="s04Texto2" />
            <port id="pTopico3" component="s04Topico3" />
            <port id="pTexto3" component="s04Texto3" />
            <port id="pTopico4" component="s04Topico4" />
            <port id="pTexto4" component="s04Texto4" />
            <port id="pHub" component="s04Hub" />
            <media id="s04Titulo" src="texto/04-titulo.txt" descriptor="est#dTitulo">
                <property name="bounds" value="6%,22.5%,88%,8%" />
            </media>
            <media id="s04Parceiros" src="texto/04-parceiros.txt" descriptor="est#dNota">
                <property name="bounds" value="6%,30.5%,88%,4.5%" />
            </media>
            <media id="s04Topico1" src="texto/04-topico1.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,37%,42%,5%" />
            </media>
            <media id="s04Texto1" src="texto/04-texto1.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,41.6%,42%,8.9%" />
            </media>
            <media id="s04Topico2" src="texto/04-topico2.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,51.5%,42%,5%" />
            </media>
            <media id="s04Texto2" src="texto/04-texto2.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,56.1%,42%,8.9%" />
            </media>
            <media id="s04Topico3" src="texto/04-topico3.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,66%,42%,5%" />
            </media>
            <media id="s04Texto3" src="texto/04-texto3.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,70.6%,42%,8.9%" />
            </media>
            <media id="s04Topico4" src="texto/04-topico4.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,80.5%,42%,5%" />
            </media>
            <media id="s04Texto4" src="texto/04-texto4.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,85.1%,42%,8.9%" />
            </media>
            <media id="s04Hub" src="media/04-testbed.svg" descriptor="est#dFigura">
                <property name="bounds" value="52%,36%,43%,58%" />
            </media>
        </context>
    </body>
</ncl>
