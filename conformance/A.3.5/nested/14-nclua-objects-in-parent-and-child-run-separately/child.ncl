<?xml version="1.0" encoding="UTF-8"?>
<!-- The child's NCLua object has the same src as the parent's, and its edit names a node of this
     document only (D.5.6 p.386). -->
<ncl id="nestedNcluaChild" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body id="childBody">
    <port id="pLua" component="lua" />
    <port id="pTarget" component="target" />
    <media id="lua" src="scripts/shared.lua">
      <property name="go" />
    </media>
    <media id="target" src="target.png">
      <property name="count" value="0" />
    </media>
  </body>
</ncl>
