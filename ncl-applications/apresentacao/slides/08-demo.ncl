<?xml version="1.0" encoding="UTF-8"?>
<!-- Slide 08. The tv-shopping Integration bundle recorded in watch mode, as a video media beside the slide's text.
     Replace slides/media/tv-shopping-watch.mp4 with the recording.
     main.ncl reuses the context "slide" through refer and navigates by its port pPage, the title
     (A.3.12 pp.138-139). Text is text/plain styled by the descriptors of estilo.ncl (A.3.7 pp.121-123 Table A.21);
     each media's bounds places it (A.3.6 p.119). -->
<ncl id="s08Doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <descriptorBase>
            <importBase alias="est" documentURI="estilo.ncl" />
        </descriptorBase>
    </head>
    <body>
        <context id="slide">
            <port id="pPage" component="s08Titulo" />
            <port id="pVideo" component="s08Video" />
            <port id="pTopico1" component="s08Topico1" />
            <port id="pTexto1" component="s08Texto1" />
            <port id="pTopico2" component="s08Topico2" />
            <port id="pTexto2" component="s08Texto2" />
            <port id="pTopico3" component="s08Topico3" />
            <port id="pTexto3" component="s08Texto3" />
            <port id="pTopico4" component="s08Topico4" />
            <port id="pTexto4" component="s08Texto4" />
            <media id="s08Titulo" src="texto/08-titulo.txt" descriptor="est#dTitulo">
                <property name="bounds" value="6%,22.5%,88%,8%" />
            </media>
            <media id="s08Video" src="media/tv-shopping-watch.mp4" descriptor="est#dVideo">
                <property name="bounds" value="5%,33%,56%,56%" />
            </media>
            <media id="s08Topico1" src="texto/08-topico1.txt" descriptor="est#dTopico">
                <property name="bounds" value="64%,33%,31%,5%" />
            </media>
            <media id="s08Texto1" src="texto/08-texto1.txt" descriptor="est#dTexto">
                <property name="bounds" value="64%,37.6%,31%,9.9%" />
            </media>
            <media id="s08Topico2" src="texto/08-topico2.txt" descriptor="est#dTopico">
                <property name="bounds" value="64%,48.5%,31%,5%" />
            </media>
            <media id="s08Texto2" src="texto/08-texto2.txt" descriptor="est#dTexto">
                <property name="bounds" value="64%,53.1%,31%,9.9%" />
            </media>
            <media id="s08Topico3" src="texto/08-topico3.txt" descriptor="est#dTopico">
                <property name="bounds" value="64%,64%,31%,5%" />
            </media>
            <media id="s08Texto3" src="texto/08-texto3.txt" descriptor="est#dTexto">
                <property name="bounds" value="64%,68.6%,31%,9.9%" />
            </media>
            <media id="s08Topico4" src="texto/08-topico4.txt" descriptor="est#dTopico">
                <property name="bounds" value="64%,79.5%,31%,5%" />
            </media>
            <media id="s08Texto4" src="texto/08-texto4.txt" descriptor="est#dTexto">
                <property name="bounds" value="64%,84.1%,31%,9.9%" />
            </media>
        </context>
    </body>
</ncl>
