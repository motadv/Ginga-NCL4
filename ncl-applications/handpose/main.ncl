<?xml version="1.0" encoding="UTF-8"?>
<!--
  Hand-pose demo bundle.
  The same looping video, logo, caption and soundtrack as the `demo` bundle, but
  pause/resume is driven by hand poses seen through the webcam by the Multimodal
  component (a third wire participant), with the keyboard-selection path kept as
  the no-camera fallback. `demo` stays untouched as the selection-only comparison.

  Input paths:

    OPEN_PALM  -> pause videoMain        THUMBS_UP -> resume videoMain
    ENTER on the focused button -> pause / resume videoMain   (fallback)

  Both paths converge on videoMain and do nothing but pause/resume it. The visible
  button is a STATUS DISPLAY, not a gate: it follows the video's own state via
  onPause/onResume, so it flips correctly no matter which input caused the change.
  "The button should follow the video's state, not define it."

  A hand-pose legend sits bottom-right, just above the logo. legendClosed (a Lucide
  `pointer` badge) and legendOpen (the pose->action panel) share ONE region and are
  never co-presented — the closed badge and the open box alternate,
  so binding onHandPoseRecognition key="POINTING_UP" to BOTH makes the pose a toggle:
  whichever is presented catches it and swaps in the other. It is
  independent of the video — toggling the legend neither pauses nor resumes. A real
  <context> was the natural expression and is not available, so the legend is
  flat media.

  Poses reach here as recognitions on the wire's multimodal branch; the
  engine dispatches them to every eligible bind and the `key` filter separates the
  three poses. $-substitution into a condition key is not implemented
  yet, so each `key` is written literally on the <simpleCondition> (docs/guides/hand-poses.md).
-->
<ncl id="handPoseApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="videoRegion" left="0%" top="0%" width="100%" height="100%" zIndex="1" />
            <!-- width/height intentionally unit-less: the player appends px. -->
            <!-- Logo anchored bottom-right; the legend sits directly above it. -->
            <region id="logoRegion" left="80%" top="80%" width="180" height="90" zIndex="3" />
            <!-- Caption kept to the left column so it never sits behind the
                 legend (right) or the control button (top-left). -->
            <region id="captionRegion" left="6%" top="84%" width="72%" height="10%" zIndex="2" />
            <!-- Shared slot: pause and resume buttons never coexist here. -->
            <region id="controlRegion" left="6%" top="8%" width="64" height="64" zIndex="4" />
            <!-- Shared slot: legendClosed and legendOpen never coexist here.
                 Sits just above logoRegion (bottom edge ~76%) without clipping it. -->
            <region id="legendRegion" left="70%" top="46%" width="340" height="220" zIndex="4" />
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
            <descriptor id="descLegend" region="legendRegion" />
        </descriptorBase>

        <connectorBase>
            <causalConnector id="onEndStart">
                <simpleCondition role="onEnd" />
                <simpleAction role="start" />
            </causalConnector>

            <!-- ENTER fallback: select only pauses/resumes the video. The button
                 swap is NOT here anymore — it is driven by the video's own
                 onPause/onResume below, so pose and ENTER share one display path. -->
            <causalConnector id="onSelectionPause">
                <simpleCondition role="onSelection" />
                <simpleAction role="pause" />
            </causalConnector>
            <causalConnector id="onSelectionResume">
                <simpleCondition role="onSelection" />
                <simpleAction role="resume" />
            </causalConnector>

            <!-- Hand pose: OPEN_PALM pauses, THUMBS_UP resumes. -->
            <causalConnector id="onHandPosePause">
                <simpleCondition role="onHandPoseRecognition" key="OPEN_PALM" />
                <simpleAction role="pause" />
            </causalConnector>
            <causalConnector id="onHandPoseResume">
                <simpleCondition role="onHandPoseRecognition" key="THUMBS_UP" />
                <simpleAction role="resume" />
            </causalConnector>

            <!-- The button follows the video: when the video pauses, swap the
                 pause glyph out for play; when it resumes, swap back. Both roles
                 are already supported and pause/resumeComponent already fire the
                 transitions, so this is authoring only. -->
            <causalConnector id="onPauseSwap">
                <simpleCondition role="onPause" />
                <compoundAction operator="seq">
                    <simpleAction role="stop" />
                    <simpleAction role="start" />
                </compoundAction>
            </causalConnector>
            <causalConnector id="onResumeSwap">
                <simpleCondition role="onResume" />
                <compoundAction operator="seq">
                    <simpleAction role="stop" />
                    <simpleAction role="start" />
                </compoundAction>
            </causalConnector>

            <!-- The soundtrack follows the video's own state, exactly like the
                 button: whatever input pauses/resumes the video (pose or ENTER)
                 fires onPause/onResume, and the music pauses/resumes with it. -->
            <causalConnector id="onPausePropagate">
                <simpleCondition role="onPause" />
                <simpleAction role="pause" />
            </causalConnector>
            <causalConnector id="onResumePropagate">
                <simpleCondition role="onResume" />
                <simpleAction role="resume" />
            </causalConnector>

            <!-- POINTING_UP toggles the legend. Bound to whichever half is
                 presented; that half stops itself and starts the other. -->
            <causalConnector id="onHandPoseToggle">
                <simpleCondition role="onHandPoseRecognition" key="POINTING_UP" />
                <compoundAction operator="seq">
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
        <!-- Only the pause button and the closed legend are ported: each shows
             first, and its counterpart is started on demand by a swap link. -->
        <port id="pPause" component="pauseBtn" />
        <port id="pLegend" component="legendClosed" />

        <media id="videoMain" src="media/sample-video.mp4" descriptor="descVideo" />
        <media id="logo" src="media/logo.png" descriptor="descLogo" />
        <media id="caption" src="media/caption.txt" descriptor="descCaption" />
        <!-- Document-controlled soundtrack: invisible audio, no region. -->
        <media id="soundtrack" src="media/coconut_mall_mario_kart_wii_ost.mp3" />
        <!-- Focusable pause/resume buttons (copied Lucide icons). -->
        <media id="pauseBtn" src="media/pause.svg" descriptor="descPause" />
        <media id="resumeBtn" src="media/play.svg" descriptor="descResume" />
        <!-- Hand-pose legend, placeholder glyphs. -->
        <media id="legendClosed" src="media/legend-closed.svg" descriptor="descLegend" />
        <media id="legendOpen" src="media/legend-open.svg" descriptor="descLegend" />

        <!-- Loop the video so the demo keeps playing. -->
        <link xconnector="onEndStart">
            <bind role="onEnd" component="videoMain" />
            <bind role="start" component="videoMain" />
        </link>

        <!-- Hand pose OPEN_PALM: pause the video. -->
        <link xconnector="onHandPosePause">
            <bind role="onHandPoseRecognition" component="videoMain" />
            <bind role="pause" component="videoMain" />
        </link>
        <!-- Hand pose THUMBS_UP: resume the video. -->
        <link xconnector="onHandPoseResume">
            <bind role="onHandPoseRecognition" component="videoMain" />
            <bind role="resume" component="videoMain" />
        </link>

        <!-- ENTER fallback on the focused button: pause / resume the video. -->
        <link xconnector="onSelectionPause">
            <bind role="onSelection" component="pauseBtn" />
            <bind role="pause" component="videoMain" />
        </link>
        <link xconnector="onSelectionResume">
            <bind role="onSelection" component="resumeBtn" />
            <bind role="resume" component="videoMain" />
        </link>

        <!-- The button is a status display: it follows the video's own state. -->
        <link xconnector="onPauseSwap">
            <bind role="onPause" component="videoMain" />
            <bind role="stop" component="pauseBtn" />
            <bind role="start" component="resumeBtn" />
        </link>
        <link xconnector="onResumeSwap">
            <bind role="onResume" component="videoMain" />
            <bind role="stop" component="resumeBtn" />
            <bind role="start" component="pauseBtn" />
        </link>

        <!-- The soundtrack pauses / resumes together with the video. -->
        <link xconnector="onPausePropagate">
            <bind role="onPause" component="videoMain" />
            <bind role="pause" component="soundtrack" />
        </link>
        <link xconnector="onResumePropagate">
            <bind role="onResume" component="videoMain" />
            <bind role="resume" component="soundtrack" />
        </link>

        <!-- POINTING_UP toggles the legend open / closed, independent of the video. -->
        <link xconnector="onHandPoseToggle">
            <bind role="onHandPoseRecognition" component="legendClosed" />
            <bind role="stop" component="legendClosed" />
            <bind role="start" component="legendOpen" />
        </link>
        <link xconnector="onHandPoseToggle">
            <bind role="onHandPoseRecognition" component="legendOpen" />
            <bind role="stop" component="legendOpen" />
            <bind role="start" component="legendClosed" />
        </link>
    </body>
</ncl>
