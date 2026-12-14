<?xml version="1.0" encoding="UTF-8"?>
<!-- Slide 07. The message exchange Player, broker, Shell and Kernel for one key.
     main.ncl reuses the context "slide" through refer and navigates by its port pPage, the title
     (A.3.12 pp.138-139). Text is text/plain styled by the descriptors of estilo.ncl (A.3.7 pp.121-123 Table A.21);
     each media's bounds places it (A.3.6 p.119). -->
<ncl id="s07Doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <descriptorBase>
            <importBase alias="est" documentURI="estilo.ncl" />
        </descriptorBase>
    </head>
    <body>
        <context id="slide">
            <port id="pPage" component="s07Titulo" />
            <port id="pSequencia" component="s07Sequencia" />
            <port id="pTopico1" component="s07Topico1" />
            <port id="pTopicos" component="s07Topicos" />
            <port id="pTopico2" component="s07Topico2" />
            <port id="pTexto2" component="s07Texto2" />
            <port id="pTopico3" component="s07Topico3" />
            <port id="pTexto3" component="s07Texto3" />
            <media id="s07Titulo" src="texto/07-titulo.txt" descriptor="est#dTitulo">
                <property name="bounds" value="6%,22.5%,88%,8%" />
            </media>
            <media id="s07Sequencia" src="media/07-sequencia.svg" descriptor="est#dFigura">
                <property name="bounds" value="4%,31%,56%,65%" />
            </media>
            <media id="s07Topico1" src="texto/07-topico1.txt" descriptor="est#dTopico">
                <property name="bounds" value="63%,31%,33%,5%" />
            </media>
            <media id="s07Topicos" src="texto/07-topicos.txt" descriptor="est#dCodigo">
                <property name="bounds" value="63%,36%,33%,26%" />
            </media>
            <media id="s07Topico2" src="texto/07-topico2.txt" descriptor="est#dTopico">
                <property name="bounds" value="63%,64%,33%,5%" />
            </media>
            <media id="s07Texto2" src="texto/07-texto2.txt" descriptor="est#dTexto">
                <property name="bounds" value="63%,68.6%,33%,11%" />
            </media>
            <media id="s07Topico3" src="texto/07-topico3.txt" descriptor="est#dTopico">
                <property name="bounds" value="63%,81%,33%,5%" />
            </media>
            <media id="s07Texto3" src="texto/07-texto3.txt" descriptor="est#dTexto">
                <property name="bounds" value="63%,85.6%,33%,8%" />
            </media>
        </context>
    </body>
</ncl>
