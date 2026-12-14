<?xml version="1.0" encoding="UTF-8"?>
<!-- Slide 03. Reuse of .ncl files by swapping only media files, modular reuse, and TV 3.0 use cases (A.1, A.3.12).
     main.ncl reuses the context "slide" through refer and navigates by its port pPage, the title
     (A.3.12 pp.138-139). Text is text/plain styled by the descriptors of estilo.ncl (A.3.7 pp.121-123 Table A.21);
     each media's bounds places it (A.3.6 p.119). -->
<ncl id="s03Doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <descriptorBase>
            <importBase alias="est" documentURI="estilo.ncl" />
        </descriptorBase>
    </head>
    <body>
        <context id="slide">
            <port id="pPage" component="s03Titulo" />
            <port id="pReuso" component="s03Reuso" />
            <port id="pTopico1" component="s03Topico1" />
            <port id="pTexto1" component="s03Texto1" />
            <port id="pTopico2" component="s03Topico2" />
            <port id="pTexto2" component="s03Texto2" />
            <port id="pTopico3" component="s03Topico3" />
            <port id="pTexto3" component="s03Texto3" />
            <port id="pTopico4" component="s03Topico4" />
            <port id="pTexto4" component="s03Texto4" />
            <media id="s03Titulo" src="texto/03-titulo.txt" descriptor="est#dTitulo">
                <property name="bounds" value="6%,22.5%,88%,8%" />
            </media>
            <media id="s03Reuso" src="media/03-reuso.svg" descriptor="est#dFigura">
                <property name="bounds" value="5%,32%,44%,61%" />
            </media>
            <media id="s03Topico1" src="texto/03-topico1.txt" descriptor="est#dTopico">
                <property name="bounds" value="52%,33%,43%,5%" />
            </media>
            <media id="s03Texto1" src="texto/03-texto1.txt" descriptor="est#dTexto">
                <property name="bounds" value="52%,37.6%,43%,9.9%" />
            </media>
            <media id="s03Topico2" src="texto/03-topico2.txt" descriptor="est#dTopico">
                <property name="bounds" value="52%,48.5%,43%,5%" />
            </media>
            <media id="s03Texto2" src="texto/03-texto2.txt" descriptor="est#dTexto">
                <property name="bounds" value="52%,53.1%,43%,9.9%" />
            </media>
            <media id="s03Topico3" src="texto/03-topico3.txt" descriptor="est#dTopico">
                <property name="bounds" value="52%,64%,43%,5%" />
            </media>
            <media id="s03Texto3" src="texto/03-texto3.txt" descriptor="est#dTexto">
                <property name="bounds" value="52%,68.6%,43%,9.9%" />
            </media>
            <media id="s03Topico4" src="texto/03-topico4.txt" descriptor="est#dTopico">
                <property name="bounds" value="52%,79.5%,43%,5%" />
            </media>
            <media id="s03Texto4" src="texto/03-texto4.txt" descriptor="est#dTexto">
                <property name="bounds" value="52%,84.1%,43%,9.9%" />
            </media>
        </context>
    </body>
</ncl>
