<?xml version="1.0" encoding="UTF-8"?>
<!-- Slide 09. Kernel benchmarks against the time of one frame.
     main.ncl reuses the context "slide" through refer and navigates by its port pPage, the title
     (A.3.12 pp.138-139). Text is text/plain styled by the descriptors of estilo.ncl (A.3.7 pp.121-123 Table A.21);
     each media's bounds places it (A.3.6 p.119). -->
<ncl id="s09Doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <descriptorBase>
            <importBase alias="est" documentURI="estilo.ncl" />
        </descriptorBase>
    </head>
    <body>
        <context id="slide">
            <port id="pPage" component="s09Titulo" />
            <port id="pGrafico" component="s09Grafico" />
            <port id="pTopico1" component="s09Topico1" />
            <port id="pTexto1" component="s09Texto1" />
            <port id="pTopico2" component="s09Topico2" />
            <port id="pTexto2" component="s09Texto2" />
            <port id="pTopico3" component="s09Topico3" />
            <port id="pTexto3" component="s09Texto3" />
            <port id="pTopico4" component="s09Topico4" />
            <port id="pTexto4" component="s09Texto4" />
            <media id="s09Titulo" src="texto/09-titulo.txt" descriptor="est#dTitulo">
                <property name="bounds" value="6%,22.5%,88%,8%" />
            </media>
            <media id="s09Grafico" src="media/09-benchmarks.svg" descriptor="est#dFigura">
                <property name="bounds" value="4%,31%,58%,64%" />
            </media>
            <media id="s09Topico1" src="texto/09-topico1.txt" descriptor="est#dTopico">
                <property name="bounds" value="65%,32%,31%,5%" />
            </media>
            <media id="s09Texto1" src="texto/09-texto1.txt" descriptor="est#dTexto">
                <property name="bounds" value="65%,36.6%,31%,9.9%" />
            </media>
            <media id="s09Topico2" src="texto/09-topico2.txt" descriptor="est#dTopico">
                <property name="bounds" value="65%,47.5%,31%,5%" />
            </media>
            <media id="s09Texto2" src="texto/09-texto2.txt" descriptor="est#dTexto">
                <property name="bounds" value="65%,52.1%,31%,9.9%" />
            </media>
            <media id="s09Topico3" src="texto/09-topico3.txt" descriptor="est#dTopico">
                <property name="bounds" value="65%,63%,31%,5%" />
            </media>
            <media id="s09Texto3" src="texto/09-texto3.txt" descriptor="est#dTexto">
                <property name="bounds" value="65%,67.6%,31%,9.9%" />
            </media>
            <media id="s09Topico4" src="texto/09-topico4.txt" descriptor="est#dTopico">
                <property name="bounds" value="65%,78.5%,31%,5%" />
            </media>
            <media id="s09Texto4" src="texto/09-texto4.txt" descriptor="est#dTexto">
                <property name="bounds" value="65%,83.1%,31%,9.9%" />
            </media>
        </context>
    </body>
</ncl>
