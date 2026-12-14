<?xml version="1.0" encoding="UTF-8"?>
<!-- The Nested document: its body runs when the embedding media starts, and pChild's transition
     mirrors to the media's aChild area (A.3.5 pp.112-113, ADR nested-ncl-documents). -->
<ncl id="e2eNestedChild" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="greenRegion" left="5%" top="10%" width="40%" height="40%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descGreen" region="greenRegion" />
        </descriptorBase>
    </head>
    <body id="childBody">
        <port id="pChild" component="green" />
        <media id="green" src="shared/image-3.png" descriptor="descGreen" />
    </body>
</ncl>
