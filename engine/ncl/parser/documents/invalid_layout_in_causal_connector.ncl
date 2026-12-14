<?xml version="1.0" encoding="UTF-8"?>
<!--
  CausalConnectorProfile document that uses <regionBase>/<region>, Layout module
  elements the profile does not include (A.3.1 p.97).
  Expected: the load fails with module-not-in-profile errors.
-->
<ncl id="layoutInConnectorApp" xmlns="http://www.ncl.org.br/NCL4.0/CausalConnectorProfile">
  <head>
    <regionBase>
      <region id="r1" width="100%" height="100%"/>
    </regionBase>
  </head>
</ncl>
