<?xml version="1.0" encoding="UTF-8"?>
<!-- Slide 00. Capa: the lab's template, title, authors and institutions, every line centred.
     main.ncl reuses the context "slide" through refer and navigates by its port pPage, the title
     (A.3.12 pp.138-139). Text is text/plain styled by the descriptors of estilo.ncl (A.3.7 pp.121-123
Table A.21);
     each media's bounds places it (A.3.6 p.119). -->
<ncl id="s00Doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <descriptorBase>
            <importBase alias="est" documentURI="estilo.ncl" />
        </descriptorBase>
    </head>
    <body>
        <context id="slide">
            <port id="pPage" component="s00Titulo" />
            <port id="pAutores" component="s00Autores" />
            <port id="pInstituto" component="s00Instituto" />
            <port id="pUniversidade" component="s00Universidade" />
            <media id="s00Titulo" src="texto/00-titulo.txt" descriptor="est#dCapaTitulo">
                <property name="bounds" value="5%,36%,90%,9%" />
            </media>
            <media id="s00Autores" src="texto/00-autores.txt" descriptor="est#dCapaAutores">
                <property name="bounds" value="5%,56%,90%,6%" />
            </media>

            <media id="s00Instituto" src="texto/00-instituto.txt"
                descriptor="est#dCapaInstituicao">
                <property name="bounds" value="5%,78.3%,90%,4%" />
            </media>
            <media id="s00Universidade" src="texto/00-universidade.txt"
                descriptor="est#dCapaUniversidade">
                <property name="bounds" value="5%,84%,90%,5%" />
            </media>
        </context>
    </body>
</ncl>