<?xml version="1.0" encoding="UTF-8"?>
<!-- The child's Link assesses the child's NCLua instance by the path the parent publishes, so it
     reaches the running player rather than starting another one (A.4.5 p.188, ADR nested-ncl-documents). -->
<ncl id="nestedAssessment" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body id="main">
    <port id="pDocument" component="document" />
    <media id="document" src="child.ncl" />
  </body>
</ncl>
