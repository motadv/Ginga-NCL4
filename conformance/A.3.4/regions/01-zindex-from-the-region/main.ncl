<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="r7" width="10" zIndex="7"/>
      <region id="r0" width="10"/>
    </regionBase>
    <descriptorBase>
      <descriptor id="d7" region="r7"/>
      <descriptor id="d0" region="r0"/>
    </descriptorBase>
  </head>
  <body>
    <port id="p" component="m7"/>
    <media id="m7" src="a.png" descriptor="d7"/>
    <media id="m0" src="b.png" descriptor="d0"/>
  </body>
</ncl>
