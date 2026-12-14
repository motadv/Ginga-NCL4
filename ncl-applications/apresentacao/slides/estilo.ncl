<?xml version="1.0" encoding="UTF-8"?>
<!-- The deck's look, imported as est#id by every slide (A.3.12 p.137): one descriptor per kind of text, set by
     the Text properties of Table A.21 (A.3.7 pp.121-123). A media places itself by its own bounds over the
     region's full screen (A.3.6 p.119). Sizes are pixels for a 1920x1080 screen.
     A style locator is written from the bundle root, as the Engine does not yet rebase it from this document. -->
<ncl id="deckStyle" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <!-- Over main.ncl's background (1) and header (2). -->
            <region id="estRSlide" left="0%" top="0%" width="100%" height="100%" zIndex="3" />
            <!-- Slide 10's question, over its answer. -->
            <region id="estRQuestion" left="0%" top="0%" width="100%" height="100%" zIndex="4" />
        </regionBase>
        <descriptorBase>
            <descriptor id="dCapaTitulo" region="estRSlide">
                <descriptorParam name="fontSize" value="64px" />
                <descriptorParam name="fontWeight" value="bold" />
                <descriptorParam name="fontColor" value="black" />
                <descriptorParam name="style" value="/slides/estilo/centro.css" />
            </descriptor>
            <descriptor id="dCapaAutores" region="estRSlide">
                <descriptorParam name="fontSize" value="38px" />
                <descriptorParam name="fontColor" value="#8c8c8c" />
                <descriptorParam name="style" value="/slides/estilo/centro.css" />
            </descriptor>
            <descriptor id="dCapaInstituicao" region="estRSlide">
                <descriptorParam name="fontSize" value="25px" />
                <descriptorParam name="fontWeight" value="bold" />
                <descriptorParam name="fontColor" value="black" />
                <descriptorParam name="style" value="/slides/estilo/centro.css" />
            </descriptor>
            <descriptor id="dCapaUniversidade" region="estRSlide">
                <descriptorParam name="fontSize" value="30px" />
                <descriptorParam name="fontColor" value="black" />
                <descriptorParam name="style" value="/slides/estilo/centro.css" />
            </descriptor>

            <descriptor id="dTitulo" region="estRSlide">
                <descriptorParam name="fontSize" value="52px" />
                <descriptorParam name="fontWeight" value="bold" />
                <descriptorParam name="fontColor" value="black" />
            </descriptor>
            <descriptor id="dTopico" region="estRSlide">
                <descriptorParam name="fontSize" value="30px" />
                <descriptorParam name="fontWeight" value="bold" />
                <descriptorParam name="fontColor" value="#0b5fa5" />
            </descriptor>
            <descriptor id="dTexto" region="estRSlide">
                <descriptorParam name="fontSize" value="26px" />
                <descriptorParam name="fontColor" value="#333333" />
            </descriptor>
            <descriptor id="dNota" region="estRSlide">
                <descriptorParam name="fontSize" value="26px" />
                <descriptorParam name="fontColor" value="#6b6b6b" />
            </descriptor>
            <descriptor id="dCartao" region="estRSlide">
                <descriptorParam name="fontSize" value="26px" />
                <descriptorParam name="fontColor" value="#1f1f1f" />
                <descriptorParam name="background" value="#eef3f9" />
                <descriptorParam name="style" value="/slides/estilo/cartao.css" />
            </descriptor>
            <descriptor id="dCodigo" region="estRSlide">
                <descriptorParam name="fontFamily" value="Noto Sans Mono, monospace" />
                <descriptorParam name="fontSize" value="20px" />
                <descriptorParam name="fontColor" value="#1f1f1f" />
                <descriptorParam name="background" value="#f3f3f3" />
                <descriptorParam name="style" value="/slides/estilo/codigo.css" />
            </descriptor>
            <descriptor id="dNumero" region="estRSlide">
                <descriptorParam name="fontSize" value="44px" />
                <descriptorParam name="fontWeight" value="bold" />
                <descriptorParam name="fontColor" value="#0b5fa5" />
            </descriptor>
            <descriptor id="dFecho" region="estRSlide">
                <descriptorParam name="fontSize" value="44px" />
                <descriptorParam name="fontWeight" value="bold" />
                <descriptorParam name="fontColor" value="black" />
            </descriptor>

            <descriptor id="dFigura" region="estRSlide" />
            <descriptor id="dVideo" region="estRSlide" />
            <descriptor id="dQuestao" region="estRQuestion" />
        </descriptorBase>
    </head>
    <body />
</ncl>
