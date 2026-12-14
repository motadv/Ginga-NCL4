<?xml version="1.0" encoding="UTF-8"?>
<!-- A ten-to-fifteen-minute talk about this project, written as the NCL 4.0 application it ends up revealing itself to be.

     The look is the MidiaCom/UFF template: a white background and a header, the two logos over a blue bar and a
     purple line, both started once here and kept across slides. Every visible element is a media: text/plain
     styled by the Text properties (A.3.7 pp.121-123 Table A.21), images and one video.

     Each slide is a document of its own in slides/, imported here and reused as a context through refer
     (A.3.12 pp.137-139); it holds only its own title, text and figures.

       CURSOR_RIGHT   next slide      CURSOR_LEFT   previous slide

     Navigation is one link per key and slide: the key, on the current slide's title, starts the neighbour
     and stops the current context, which stops everything in it (A.3.9 Table A.29, A.4.3.4 p.186). A key
     reaches only media that were occurring when it was pressed, so one press moves one slide.
     The last slide keeps CURSOR_RIGHT for itself: it is the reveal (slides/10-revelacao.ncl).

     The counter at the bottom right is one NCLua media, started once; each slide's begin sets its page
     property, and the script redraws "page/total" (A.4.5 p.187, D.5.5 pp.385-386). No Text property sets
     a text's content (A.3.7 Table A.21), so a text/plain media could not be the counter. -->
<ncl id="apresentacao" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <importedDocumentBase>
            <importNCL alias="s00" documentURI="slides/00-capa.ncl" />
            <importNCL alias="s01" documentURI="slides/01-tv30.ncl" />
            <importNCL alias="s02" documentURI="slides/02-ncl.ncl" />
            <importNCL alias="s03" documentURI="slides/03-reuso.ncl" />
            <importNCL alias="s04" documentURI="slides/04-testbed.ncl" />
            <importNCL alias="s05" documentURI="slides/05-arquitetura.ncl" />
            <importNCL alias="s06" documentURI="slides/06-parser.ncl" />
            <importNCL alias="s07" documentURI="slides/07-mensagens.ncl" />
            <importNCL alias="s08" documentURI="slides/08-demo.ncl" />
            <importNCL alias="s09" documentURI="slides/09-benchmarks.ncl" />
            <importNCL alias="s10" documentURI="slides/10-revelacao.ncl" />
        </importedDocumentBase>
        <regionBase>
            <region id="rBackground" left="0%" top="0%" width="100%" height="100%" zIndex="1" />
            <region id="rHeader" left="0%" top="0%" width="100%" height="100%" zIndex="2" />
            <!-- Over every slide, the reveal's question included. -->
            <region id="rCounter" left="0%" top="0%" width="100%" height="100%" zIndex="5" />
        </regionBase>
        <descriptorBase>
            <descriptor id="dBackground" region="rBackground" />
            <descriptor id="dHeader" region="rHeader" />
            <descriptor id="dCounter" region="rCounter" />
        </descriptorBase>
        <connectorBase>
            <importBase alias="conn" documentURI="slides/connectors.ncl" />
        </connectorBase>
    </head>
    <body>
        <port id="pBackground" component="background" />
        <port id="pHeader" component="header" />
        <port id="pCounter" component="counter" />
        <port id="pFirstSlide" component="capa" />

        <media id="background" src="slides/media/fundo.svg" descriptor="dBackground" />

        <!-- Placed as the template places them on a 16:9 screen (A.3.6 p.119). -->
        <context id="header">
            <port id="pLogoMidiacom" component="logoMidiacom" />
            <port id="pLogoUff" component="logoUff" />
            <port id="pBand" component="band" />
            <media id="logoMidiacom" src="slides/media/logo-midiacom.svg" descriptor="dHeader">
                <property name="bounds" value="1.05%,1.75%,18.07%,13.04%" />
            </media>
            <media id="logoUff" src="slides/media/logo-uff.svg" descriptor="dHeader">
                <property name="bounds" value="86.47%,2.69%,12.25%,11.16%" />
            </media>
            <!-- The blue bar and, under it, the thin purple line, across the full width. -->
            <media id="band" src="slides/media/faixa.svg" descriptor="dHeader">
                <property name="bounds" value="0%,17.04%,100%,2.41%" />
            </media>
        </context>

        <media id="counter" src="slides/scripts/contador.lua" descriptor="dCounter">
            <property name="bounds" value="84%,93%,14%,5%" />
            <property name="page" />
        </media>

        <context id="capa" refer="s00#slide" />
        <context id="tv30" refer="s01#slide" />
        <context id="ncl" refer="s02#slide" />
        <context id="reuso" refer="s03#slide" />
        <context id="testbed" refer="s04#slide" />
        <context id="arquitetura" refer="s05#slide" />
        <context id="parser" refer="s06#slide" />
        <context id="mensagens" refer="s07#slide" />
        <context id="demo" refer="s08#slide" />
        <context id="benchmarks" refer="s09#slide" />
        <context id="revelacao" refer="s10#slide" />

        <!-- Counter. -->
        <link id="lCapaCounts" xconnector="conn#onBeginSet">
            <linkParam name="value" value="1" />
            <bind role="onBegin" component="capa" />
            <bind role="set" component="counter" interface="page" />
        </link>
        <link id="lTv30Counts" xconnector="conn#onBeginSet">
            <linkParam name="value" value="2" />
            <bind role="onBegin" component="tv30" />
            <bind role="set" component="counter" interface="page" />
        </link>
        <link id="lNclCounts" xconnector="conn#onBeginSet">
            <linkParam name="value" value="3" />
            <bind role="onBegin" component="ncl" />
            <bind role="set" component="counter" interface="page" />
        </link>
        <link id="lReusoCounts" xconnector="conn#onBeginSet">
            <linkParam name="value" value="4" />
            <bind role="onBegin" component="reuso" />
            <bind role="set" component="counter" interface="page" />
        </link>
        <link id="lTestbedCounts" xconnector="conn#onBeginSet">
            <linkParam name="value" value="5" />
            <bind role="onBegin" component="testbed" />
            <bind role="set" component="counter" interface="page" />
        </link>
        <link id="lArquiteturaCounts" xconnector="conn#onBeginSet">
            <linkParam name="value" value="6" />
            <bind role="onBegin" component="arquitetura" />
            <bind role="set" component="counter" interface="page" />
        </link>
        <link id="lParserCounts" xconnector="conn#onBeginSet">
            <linkParam name="value" value="7" />
            <bind role="onBegin" component="parser" />
            <bind role="set" component="counter" interface="page" />
        </link>
        <link id="lMensagensCounts" xconnector="conn#onBeginSet">
            <linkParam name="value" value="8" />
            <bind role="onBegin" component="mensagens" />
            <bind role="set" component="counter" interface="page" />
        </link>
        <link id="lDemoCounts" xconnector="conn#onBeginSet">
            <linkParam name="value" value="9" />
            <bind role="onBegin" component="demo" />
            <bind role="set" component="counter" interface="page" />
        </link>
        <link id="lBenchmarksCounts" xconnector="conn#onBeginSet">
            <linkParam name="value" value="10" />
            <bind role="onBegin" component="benchmarks" />
            <bind role="set" component="counter" interface="page" />
        </link>
        <link id="lRevelacaoCounts" xconnector="conn#onBeginSet">
            <linkParam name="value" value="11" />
            <bind role="onBegin" component="revelacao" />
            <bind role="set" component="counter" interface="page" />
        </link>

        <!-- Forward. -->
        <link id="lCapaToTv30" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_RIGHT" />
            <bind role="onSelection" component="capa" interface="pPage" />
            <bind role="start" component="tv30" />
            <bind role="stop" component="capa" />
        </link>
        <link id="lTv30ToNcl" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_RIGHT" />
            <bind role="onSelection" component="tv30" interface="pPage" />
            <bind role="start" component="ncl" />
            <bind role="stop" component="tv30" />
        </link>
        <link id="lNclToReuso" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_RIGHT" />
            <bind role="onSelection" component="ncl" interface="pPage" />
            <bind role="start" component="reuso" />
            <bind role="stop" component="ncl" />
        </link>
        <link id="lReusoToTestbed" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_RIGHT" />
            <bind role="onSelection" component="reuso" interface="pPage" />
            <bind role="start" component="testbed" />
            <bind role="stop" component="reuso" />
        </link>
        <link id="lTestbedToArquitetura" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_RIGHT" />
            <bind role="onSelection" component="testbed" interface="pPage" />
            <bind role="start" component="arquitetura" />
            <bind role="stop" component="testbed" />
        </link>
        <link id="lArquiteturaToParser" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_RIGHT" />
            <bind role="onSelection" component="arquitetura" interface="pPage" />
            <bind role="start" component="parser" />
            <bind role="stop" component="arquitetura" />
        </link>
        <link id="lParserToMensagens" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_RIGHT" />
            <bind role="onSelection" component="parser" interface="pPage" />
            <bind role="start" component="mensagens" />
            <bind role="stop" component="parser" />
        </link>
        <link id="lMensagensToDemo" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_RIGHT" />
            <bind role="onSelection" component="mensagens" interface="pPage" />
            <bind role="start" component="demo" />
            <bind role="stop" component="mensagens" />
        </link>
        <link id="lDemoToBenchmarks" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_RIGHT" />
            <bind role="onSelection" component="demo" interface="pPage" />
            <bind role="start" component="benchmarks" />
            <bind role="stop" component="demo" />
        </link>
        <link id="lBenchmarksToRevelacao" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_RIGHT" />
            <bind role="onSelection" component="benchmarks" interface="pPage" />
            <bind role="start" component="revelacao" />
            <bind role="stop" component="benchmarks" />
        </link>

        <!-- Back. -->
        <link id="lTv30ToCapa" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_LEFT" />
            <bind role="onSelection" component="tv30" interface="pPage" />
            <bind role="start" component="capa" />
            <bind role="stop" component="tv30" />
        </link>
        <link id="lNclToTv30" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_LEFT" />
            <bind role="onSelection" component="ncl" interface="pPage" />
            <bind role="start" component="tv30" />
            <bind role="stop" component="ncl" />
        </link>
        <link id="lReusoToNcl" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_LEFT" />
            <bind role="onSelection" component="reuso" interface="pPage" />
            <bind role="start" component="ncl" />
            <bind role="stop" component="reuso" />
        </link>
        <link id="lTestbedToReuso" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_LEFT" />
            <bind role="onSelection" component="testbed" interface="pPage" />
            <bind role="start" component="reuso" />
            <bind role="stop" component="testbed" />
        </link>
        <link id="lArquiteturaToTestbed" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_LEFT" />
            <bind role="onSelection" component="arquitetura" interface="pPage" />
            <bind role="start" component="testbed" />
            <bind role="stop" component="arquitetura" />
        </link>
        <link id="lParserToArquitetura" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_LEFT" />
            <bind role="onSelection" component="parser" interface="pPage" />
            <bind role="start" component="arquitetura" />
            <bind role="stop" component="parser" />
        </link>
        <link id="lMensagensToParser" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_LEFT" />
            <bind role="onSelection" component="mensagens" interface="pPage" />
            <bind role="start" component="parser" />
            <bind role="stop" component="mensagens" />
        </link>
        <link id="lDemoToMensagens" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_LEFT" />
            <bind role="onSelection" component="demo" interface="pPage" />
            <bind role="start" component="mensagens" />
            <bind role="stop" component="demo" />
        </link>
        <link id="lBenchmarksToDemo" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_LEFT" />
            <bind role="onSelection" component="benchmarks" interface="pPage" />
            <bind role="start" component="demo" />
            <bind role="stop" component="benchmarks" />
        </link>
        <link id="lRevelacaoToBenchmarks" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="CURSOR_LEFT" />
            <bind role="onSelection" component="revelacao" interface="pPage" />
            <bind role="start" component="benchmarks" />
            <bind role="stop" component="revelacao" />
        </link>
    </body>
</ncl>
