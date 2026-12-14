<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <importedDocumentBase>
      <importNCL alias="a" documentURI="lib/clip.ncl"/>
      <importNCL alias="b" documentURI="lib/../lib/clip.ncl"/>
    </importedDocumentBase>
  </head>
  <body id="main">
    <context id="left">
      <media id="one" refer="a#video" instance="instSame"/>
    </context>
    <context id="right">
      <media id="two" refer="b#video" instance="instSame"/>
    </context>
  </body>
</ncl>
