<?xml version="1.0" encoding="UTF-8"?>
<!--
  Demo app bundle: the first fully visual, end-to-end document.
  A looping video fills the stage, a logo sits in the top-right corner, and a
  text caption runs along the bottom. Every src is relative to THIS document;
  the engine resolves them bundle-root-relative and the player prepends its
  single base URL.

  Keyboard select->pause flow: a focusable pause button
  (focusIndex=1, so it takes initial focus) that, when ENTER-selected, fires an
  onSelection link pausing the video. The pause icon is a copied Lucide SVG
  media.

  Unified play/pause toggle: the pause and resume buttons share ONE region
  (controlRegion), so only one is ever on screen — it reads as a single button
  whose glyph flips between pause and play. Only the pause button is ported, so
  it shows first. Selecting a button pauses/resumes the video, STOPs itself
  and STARTs the other, in that order (a seq compound action); STOP
  unpresents + unfocuses the outgoing button and START presents + focuses the
  incoming one, so the focus ring follows the visible glyph.
-->
<ncl id="demoApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="videoRegion" left="0%" top="0%" width="100%" height="100%" zIndex="1" />
            <!-- width/height intentionally unit-less: the player appends px. -->
            <region id="logoRegion" left="78%" top="6%" width="180" height="100" zIndex="3" />
            <region id="captionRegion" left="8%" top="82%" width="84%" height="10%" zIndex="2" />
            <!-- Shared slot: pause and resume buttons never coexist here. -->
            <region id="controlRegion" left="6%" top="8%" width="64" height="64" zIndex="4" />
        </regionBase>

        <descriptorBase>
            <descriptor id="descVideo" region="videoRegion" />
            <descriptor id="descLogo" region="logoRegion" />
            <descriptor id="descCaption" region="captionRegion" />
            <!-- Both buttons point at controlRegion and carry the same focusIndex:
                 only one is presented at a time, so it always holds the ring.
                 Border styling drives the focus/selection feedback. -->
            <descriptor id="descPause" region="controlRegion"
                        focusIndex="1"
                        focusBorderColor="yellow" focusBorderWidth="4"
                        selBorderColor="lime" />
            <descriptor id="descResume" region="controlRegion"
                        focusIndex="1"
                        focusBorderColor="yellow" focusBorderWidth="4"
                        selBorderColor="lime" />
        </descriptorBase>

        <connectorBase>
            <causalConnector id="onEndStart">
                <simpleCondition role="onEnd" />
                <simpleAction role="start" />
            </causalConnector>
            <!-- Select -> pause the video, swap the pause glyph out for play. -->
            <causalConnector id="onSelectionPause">
                <simpleCondition role="onSelection" />
                <compoundAction operator="seq">
                    <simpleAction role="pause" />
                    <simpleAction role="stop" />
                    <simpleAction role="start" />
                </compoundAction>
            </causalConnector>
            <!-- Select -> resume the video, swap the play glyph back to pause. -->
            <causalConnector id="onSelectionResume">
                <simpleCondition role="onSelection" />
                <compoundAction operator="seq">
                    <simpleAction role="resume" />
                    <simpleAction role="stop" />
                    <simpleAction role="start" />
                </compoundAction>
            </causalConnector>
        </connectorBase>
    </head>

    <body>
        <port id="pVideo" component="videoMain" />
        <port id="pLogo" component="logo" />
        <port id="pCaption" component="caption" />
        <port id="pSoundtrack" component="soundtrack" />
        <!-- Only the pause button is ported: it shows first; resume is started
             on demand by the toggle link, so it stays hidden until needed. -->
        <port id="pPause" component="pauseBtn" />

        <media id="videoMain" src="media/sample-video.mp4" descriptor="descVideo" />
        <media id="logo" src="media/logo.png" descriptor="descLogo" />
        <media id="caption" src="media/caption.txt" descriptor="descCaption" />
        <!-- Document-controlled soundtrack: invisible audio, no region. -->
        <media id="soundtrack" src="media/coconut_mall_mario_kart_wii_ost.mp3" />
        <!-- Focusable pause/resume buttons (copied Lucide icons). -->
        <media id="pauseBtn" src="media/pause.svg" descriptor="descPause" />
        <media id="resumeBtn" src="media/play.svg" descriptor="descResume" />

        <!-- Loop the video so the demo keeps playing. -->
        <link xconnector="onEndStart">
            <bind role="onEnd" component="videoMain" />
            <bind role="start" component="videoMain" />
        </link>

        <!-- Pause button (ENTER): pause the video, hide pause, show resume. -->
        <link xconnector="onSelectionPause">
            <bind role="onSelection" component="pauseBtn" />
            <bind role="pause" component="videoMain" />
            <bind role="stop" component="pauseBtn" />
            <bind role="start" component="resumeBtn" />
        </link>

        <!-- Resume button (ENTER): resume the video, hide resume, show pause. -->
        <link xconnector="onSelectionResume">
            <bind role="onSelection" component="resumeBtn" />
            <bind role="resume" component="videoMain" />
            <bind role="stop" component="resumeBtn" />
            <bind role="start" component="pauseBtn" />
        </link>
    </body>
</ncl>
