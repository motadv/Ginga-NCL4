<?xml version="1.0" encoding="UTF-8"?>
<!-- Slide 01. TV 3.0: what it is and why it motivates developing Ginga-NCL.
     main.ncl reuses the context "slide" through refer and navigates by its port pPage, the title
     (A.3.12 pp.138-139). Text is text/plain styled by the descriptors of estilo.ncl (A.3.7 pp.121-123 Table A.21);
     each media's bounds places it (A.3.6 p.119). -->
<ncl id="s01Doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <descriptorBase>
            <importBase alias="est" documentURI="estilo.ncl" />
        </descriptorBase>
    </head>
    <body>
        <context id="slide">
            <port id="pPage" component="s01Titulo" />
            <port id="pTopico1" component="s01Topico1" />
            <port id="pTexto1" component="s01Texto1" />
            <port id="pTopico2" component="s01Topico2" />
            <port id="pTexto2" component="s01Texto2" />
            <port id="pTopico3" component="s01Topico3" />
            <port id="pTexto3" component="s01Texto3" />
            <port id="pTopico4" component="s01Topico4" />
            <port id="pTexto4" component="s01Texto4" />
            <port id="pCamadas" component="s01Camadas" />
            <media id="s01Titulo" src="texto/01-titulo.txt" descriptor="est#dTitulo">
                <property name="bounds" value="6%,22.5%,88%,8%" />
            </media>
            <media id="s01Topico1" src="texto/01-topico1.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,33%,41%,5%" />
            </media>
            <media id="s01Texto1" src="texto/01-texto1.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,37.6%,41%,9.9%" />
            </media>
            <media id="s01Topico2" src="texto/01-topico2.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,48.5%,41%,5%" />
            </media>
            <media id="s01Texto2" src="texto/01-texto2.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,53.1%,41%,9.9%" />
            </media>
            <media id="s01Topico3" src="texto/01-topico3.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,64%,41%,5%" />
            </media>
            <media id="s01Texto3" src="texto/01-texto3.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,68.6%,41%,9.9%" />
            </media>
            <media id="s01Topico4" src="texto/01-topico4.txt" descriptor="est#dTopico">
                <property name="bounds" value="6%,79.5%,41%,5%" />
            </media>
            <media id="s01Texto4" src="texto/01-texto4.txt" descriptor="est#dTexto">
                <property name="bounds" value="6%,84.1%,41%,9.9%" />
            </media>
            <media id="s01Camadas" src="media/01-camadas.svg" descriptor="est#dFigura">
                <property name="bounds" value="50%,32%,45%,63%" />
            </media>
        </context>
    </body>
</ncl>
