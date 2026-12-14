<?xml version="1.0" encoding="UTF-8"?>
<!-- The embedding media sits in a region inside another, so its Nested document's regions compose through both. -->
<ncl id="nestedGeometry" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="screen" left="0%" top="0%" width="100%" height="100%">
        <region id="frame" left="10%" top="20%" width="50%" height="50%" zIndex="1" />
      </region>
    </regionBase>
    <descriptorBase>
      <descriptor id="media" region="frame" />
    </descriptorBase>
  </head>
  <body id="main">
    <port id="pDocument" component="document" />
    <media id="document" src="child.ncl" descriptor="media" />
  </body>
</ncl>
