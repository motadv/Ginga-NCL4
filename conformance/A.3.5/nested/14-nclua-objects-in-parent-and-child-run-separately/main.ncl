<?xml version="1.0" encoding="UTF-8"?>
<!-- Two NCLua objects share one src, one in the parent and one in the child. Each keeps its own
     Lua state and edits only its own document (A.4.5 p.188, D.5.6 p.386, ADR nested-ncl-documents). -->
<ncl id="nestedNclua" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body id="main">
    <port id="pDocument" component="document" />
    <port id="pLua" component="parentLua" />
    <port id="pTarget" component="target" />
    <media id="document" src="child.ncl" />
    <media id="parentLua" src="scripts/shared.lua">
      <property name="go" />
    </media>
    <media id="target" src="target.png">
      <property name="count" value="0" />
    </media>
  </body>
</ncl>
