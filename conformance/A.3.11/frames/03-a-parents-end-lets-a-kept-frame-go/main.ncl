<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="frozen" explicitDur="0.1s" freeze="true"/>
      <descriptor id="lasting" explicitDur="2s"/>
    </descriptorBase>
  </head>
  <body id="main">
    <port id="p" component="ctx"/>
    <context id="ctx">
      <port id="pm" component="m"/>
      <port id="pk" component="keep"/>
      <media id="m" src="m.png" descriptor="frozen"/>
      <media id="keep" src="keep.png" descriptor="lasting"/>
    </context>
  </body>
</ncl>
