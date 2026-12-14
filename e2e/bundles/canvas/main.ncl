<?xml version="1.0" encoding="UTF-8"?>
<!-- Canvas Feature bundle: an NCLua script draws through canvas, the region of its <media> (ABNT NBR 25608
     D.4 pp.364-381), and the Player renders it (ADR nclua). luaDraws has a region, so its canvas is that
     region in the Player's pixels (D.4.2 p.364); each flush puts one batch on {doc}/luaDraws/canvas,
     and the Player shows the canvas 1:1 from the region's top-left corner. luaNoCanvas has no left, right,
     top or bottom, so its canvas is nil (D.4.2 p.364). Every record a script posts out is on
     {doc}/<object>/posts (ADR nclua). A read (measureText, pixel, dump, new from an image) goes to the
     Player on {doc}/<object>/canvas/read and comes back on .../canvas/answer, so text is measured
     with the fonts it is drawn with: the document's <fontBase>, retained on {doc}/fonts (A.3.7 p.123,
     D.4.3 p.365, D.4.6 p.381, ADR nclua). luaSlide draws again on each event.timer callback, so a bar
     slides (D.5.2 p.383). -->
<ncl id="e2eCanvas" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <!-- A face no Player ships, which the Player loads from the bundle for Lua scripts (A.3.7 p.123). -->
        <fontBase>
            <font fontFamily="Bundle Serif" src="shared/serif-bold.ttf" />
        </fontBase>
        <regionBase>
            <!-- A region in pixels, so the canvas is 400 x 200 on any screen (D.4.2 p.364). -->
            <region id="drawRegion" left="2%" top="10%" width="400" height="200" zIndex="1" />
            <!-- Regions in pixels too, so each canvas has the same size on any screen (D.4.2 p.364). -->
            <region id="labelRegion" left="2%" top="55%" width="400" height="100" zIndex="1" />
            <region id="imageRegion" left="50%" top="10%" width="400" height="200" zIndex="1" />
            <region id="slideRegion" left="50%" top="55%" width="400" height="100" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descDraws" region="drawRegion" />
            <descriptor id="descLabel" region="labelRegion" />
            <descriptor id="descImage" region="imageRegion" />
            <descriptor id="descSlide" region="slideRegion" />
        </descriptorBase>
    </head>
    <body>
        <port id="pLuaDraws" component="luaDraws" />
        <port id="pLuaNoCanvas" component="luaNoCanvas" />
        <port id="pLuaLabel" component="luaLabel" />
        <port id="pLuaImage" component="luaImage" />
        <port id="pLuaSlide" component="luaSlide" />
        <!-- Its canvas is drawRegion, 400 x 200 at 2%, 10% (D.4.2 p.364). -->
        <media id="luaDraws" src="scripts/draws.lua" descriptor="descDraws" />
        <!-- No region: canvas is nil and the Player shows nothing for it (D.4.2 p.364, ADR nclua). -->
        <media id="luaNoCanvas" src="scripts/nocanvas.lua" />
        <!-- Centres CENTRED in Bundle Serif on its 400 x 100 canvas by measureText (D.4.6 p.381). -->
        <media id="luaLabel" src="scripts/label.lua" descriptor="descLabel" />
        <!-- Composes IMAGE 1 from canvas:new('../shared/image-1.png'), relative to its src (D.4.3 p.365). -->
        <media id="luaImage" src="scripts/image.lua" descriptor="descImage" />
        <!-- Slides a yellow bar across its 400 x 100 canvas on event.timer callbacks, from 1 s after its start (D.5.2 p.383). -->
        <media id="luaSlide" src="scripts/slide.lua" descriptor="descSlide" />
    </body>
</ncl>
