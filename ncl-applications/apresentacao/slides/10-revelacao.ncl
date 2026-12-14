<?xml version="1.0" encoding="UTF-8"?>
<!-- Slide 10, the last one: the reveal. It opens as an ordinary slide asking what the deck was made in.
     CURSOR_RIGHT, which main.ncl does not take on this slide, starts the answer behind the question and
     shrinks the question to the top right corner over 1.5 s, uncovering the answer: this document
     (A.3.9 Table A.29, A.3.14 pp.141-142). main.ncl reuses the context "slide" through refer and navigates
     by its port pPage, the question (A.3.12 pp.138-139). -->
<ncl id="s10Doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <descriptorBase>
            <importBase alias="est" documentURI="estilo.ncl" />
        </descriptorBase>
        <connectorBase>
            <importBase alias="conn" documentURI="connectors.ncl" />
        </connectorBase>
    </head>
    <body>
        <context id="slide">
            <port id="pPage" component="s10Questao" />
            <media id="s10Questao" src="media/10-pergunta.svg" descriptor="est#dQuestao">
                <property name="bounds" value="5%,23%,90%,72%" />
            </media>

            <context id="s10Resposta">
                <port id="pEmNcl" component="s10EmNcl" />
                <port id="pSubtitulo" component="s10Subtitulo" />
                <port id="pCodigo" component="s10Codigo" />
                <port id="pObrigado" component="s10Obrigado" />
                <port id="pNumero1" component="s10Numero1" />
                <port id="pFato1" component="s10Fato1" />
                <port id="pNumero2" component="s10Numero2" />
                <port id="pFato2" component="s10Fato2" />
                <port id="pNumero3" component="s10Numero3" />
                <port id="pFato3" component="s10Fato3" />
                <port id="pNumero4" component="s10Numero4" />
                <port id="pFato4" component="s10Fato4" />
                <media id="s10EmNcl" src="texto/10-emNcl.txt" descriptor="est#dTitulo">
                    <property name="bounds" value="6%,22.5%,59%,8%" />
                </media>
                <media id="s10Subtitulo" src="texto/10-subtitulo.txt" descriptor="est#dTexto">
                    <property name="bounds" value="6%,31%,59%,8%" />
                </media>
                <media id="s10Codigo" src="texto/10-codigo.txt" descriptor="est#dCodigo">
                    <property name="bounds" value="5%,40%,60%,44%" />
                </media>
                <media id="s10Obrigado" src="texto/10-obrigado.txt" descriptor="est#dFecho">
                    <property name="bounds" value="6%,87%,59%,7%" />
                </media>
                <media id="s10Numero1" src="texto/10-numero1.txt" descriptor="est#dNumero">
                    <property name="bounds" value="69%,49%,27%,6%" />
                </media>
                <media id="s10Fato1" src="texto/10-fato1.txt" descriptor="est#dTexto">
                    <property name="bounds" value="69%,54.6%,27%,4%" />
                </media>
                <media id="s10Numero2" src="texto/10-numero2.txt" descriptor="est#dNumero">
                    <property name="bounds" value="69%,60%,27%,6%" />
                </media>
                <media id="s10Fato2" src="texto/10-fato2.txt" descriptor="est#dTexto">
                    <property name="bounds" value="69%,65.6%,27%,4%" />
                </media>
                <media id="s10Numero3" src="texto/10-numero3.txt" descriptor="est#dNumero">
                    <property name="bounds" value="69%,71%,27%,6%" />
                </media>
                <media id="s10Fato3" src="texto/10-fato3.txt" descriptor="est#dTexto">
                    <property name="bounds" value="69%,76.6%,27%,4%" />
                </media>
                <media id="s10Numero4" src="texto/10-numero4.txt" descriptor="est#dNumero">
                    <property name="bounds" value="69%,82%,27%,6%" />
                </media>
                <media id="s10Fato4" src="texto/10-fato4.txt" descriptor="est#dTexto">
                    <property name="bounds" value="69%,87.6%,27%,4%" />
                </media>
            </context>

            <link id="s10lRightReveals" xconnector="conn#onKeyStartSetOver1500ms">
                <linkParam name="key" value="CURSOR_RIGHT" />
                <linkParam name="value" value="69%,22.5%,28%,22.4%" />
                <bind role="onSelection" component="s10Questao" />
                <bind role="start" component="s10Resposta" />
                <bind role="set" component="s10Questao" interface="bounds" />
            </link>
        </context>
    </body>
</ncl>
