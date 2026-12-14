<?xml version="1.0" encoding="UTF-8"?>
<!--
  FAIL example: region uses "-100" for width — region geometry is a non-negative
  percentage or pixel count, with "px" optional (A.3.4 p.109).
  Result: invalid dimension error.
-->
<ncl id="badDimensionApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="r1" width="-100" height="100px" zIndex="1"/>
    </regionBase>
  </head>
  <body/>
</ncl>
