<?xml version="1.0" encoding="UTF-8"?>
<!-- Import Feature bundle: an Imported document reached through the Alias of an <importNCL>, its
     descriptor and connector named alias#id (A.3.12 p.138), its media and context reused by refer
     (A.3.12 pp.138–139, Conformance A.3.12/reuse-instance), and its own <body> never presented (A.3.12 p.138, Conformance A.3.12/import). -->
<ncl id="e2eImport" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <!-- lib/lib.ncl's bases and body, named lib#id (A.3.12 p.138). -->
        <importedDocumentBase>
            <importNCL alias="lib" documentURI="lib/lib.ncl" />
        </importedDocumentBase>
        <regionBase>
            <region id="topFourthRegion" left="75.5%" top="10%" width="22.5%" height="38%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <!-- red's own host descriptor, top right, clear of the Imported document's regions. -->
            <descriptor id="descRed" region="topFourthRegion" />
        </descriptorBase>
    </head>
    <body>
        <port id="pPurple" component="purple" />
        <port id="pBlue" component="blue" />
        <port id="pPairAgain" component="pairAgain" />

        <!-- Reuses the imported purple, inheriting its src and descriptor, read in lib.ncl (A.3.12 p.139, Conformance A.3.12/import). -->
        <media id="purple" refer="lib#purple" />
        <!-- The host's own media in a descriptor of the Imported document (A.3.12 p.138). -->
        <media id="blue" src="shared/image-2.png" descriptor="lib#descBlue" />
        <!-- Reuses the imported context pair: a copy of its port, media and link (A.3.12 p.139, Conformance A.3.12/reuse-copies). -->
        <context id="pairAgain" refer="lib#pair" />
        <media id="red" src="shared/image-1.png" descriptor="descRed" />

        <!-- BLUE on purple starts red, through the Imported document's connector (A.3.12 p.138, A.3.18 Table A.29). -->
        <link id="lKeyBlueStartsRed" xconnector="lib#onBlueStart">
            <bind role="onSelection" component="purple" />
            <bind role="start" component="red" />
        </link>
    </body>
</ncl>
