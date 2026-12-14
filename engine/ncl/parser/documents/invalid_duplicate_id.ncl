<?xml version="1.0" encoding="UTF-8"?>
<!--
  FAIL example: two <region> elements share the same id "topBanner".
  Result: duplicate id error.
-->
<ncl id="dupIdApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="topBanner" width="100%" height="20%" zIndex="1"/>
      <region id="topBanner" width="100%" height="80%" top="20%" zIndex="2"/>
    </regionBase>
  </head>
  <body/>
</ncl>
