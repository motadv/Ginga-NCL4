<?xml version="1.0" encoding="UTF-8"?>
<!-- TV poll, the live-broadcast poll's Integration bundle: a live talk show that the broadcaster adds a poll to
     (docs/architecture/06-runtime.md).

     The show plays full screen with its clock burned in. It was not made with the poll: the poll
     arrives only from the transport, which the Launcher stands in for (A.3.22.1-2 p.167). The
     broadcaster adds a context, an addNode, then two addLinks: one with a time starts the poll when
     the host asks the question, at 00:00:10, and one stops it when the question ends, at 00:00:24
     (A.3.22.2 p.174 Table A.38, A.3.9 p.129 Table A.23). The poll's media are placed by their own
     <property> elements, so the App bundle reserves no region or descriptor for them (A.3.6 p.119).

     While the card is on screen a viewer answers with the remote: 1 votes YES and 2 votes NO
     (A.3.18 Table A.29). The connectors live in connectors.ncl. -->
<ncl id="tvPollDocument" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="showRegion" left="0%" top="0%" width="100%" height="100%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descShow" region="showRegion" />
        </descriptorBase>
        <connectorBase>
            <importBase alias="conn" documentURI="connectors.ncl" />
        </connectorBase>
    </head>
    <body id="tvPoll">
        <port id="pShow" component="show" />
        <!-- The talk show, 32 s, with one answer segment: the host asks the question from 10 s to 24 s
             (A.3.6 pp.117-118). -->
        <media id="show" src="shared/talk-show.mp4" descriptor="descShow">
            <area id="question" begin="10s" end="24s" />
        </media>
    </body>
</ncl>
