<?xml version="1.0" encoding="UTF-8"?>
<!--
  FAIL example: descriptor references region "doesNotExist" which was never declared.
  Result: unresolved cross-reference error (Walk 2).
-->
<ncl id="danglingRegionApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="mainRegion" width="100%" height="100%" zIndex="1"/>
    </regionBase>

    <descriptorBase>
      <descriptor id="desc1" region="doesNotExist"/>
    </descriptorBase>
  </head>

  <body>
    <media id="video" src="media/clip.mp4" descriptor="desc1"/>
  </body>
</ncl>
