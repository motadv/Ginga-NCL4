<?xml version="1.0" encoding="UTF-8"?>
<!-- A Nested document is a <media> of type application/x-ginga-NCL: its child body runs under the
     media's path and its nodes are ordinary document nodes (A.3.5 p.112, A.3.7 p.120). -->
<ncl id="nested" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="screen" left="0%" top="0%" width="100%" height="100%" zIndex="1" />
    </regionBase>
    <descriptorBase>
      <descriptor id="media" region="screen" />
    </descriptorBase>
  </head>
  <body id="main">
    <port id="pDocument" component="document" />
    <media id="document" src="child.ncl" descriptor="media" />
  </body>
</ncl>
