package main

import (
	"fmt"

	"github.com/go-gst/go-gst/gst"
)

func init() {
	gst.Init(nil)

	pipelineString := `
        udpsrc port=5000 caps="application/x-rtp,media=video,encoding-name=AV1,payload=45" !
        rtpjitterbuffer latency=200 drop-on-latency=false !
        rtpav1depay !
        av1parse !
        av1dec !
        videorate !
        video/x-raw,width=320,height=180,framerate=25/1 !
        x264enc tune=zerolatency bitrate=200 key-int-max=25 bframes=0 speed-preset=ultrafast !
        rtph264pay config-interval=1 pt=96 !
        udpsink host=127.0.0.1 port=5001 sync=false
    `

	pipeline, err := gst.NewPipelineFromString(pipelineString)
	if err != nil {
		fmt.Println("Failed to create pipeline:", err)
		return
	}

	bus := pipeline.GetPipelineBus()
	bus.AddWatch(func(msg *gst.Message) bool {
		switch msg.Type() {
		case gst.MessageEOS:
			_ = pipeline.BlockSetState(gst.StateNull)
		case gst.MessageError:
			gErr := msg.ParseError()
			if debug := gErr.DebugString(); debug != "" {
				fmt.Println("DEBUG:", debug)
			}
			_ = pipeline.BlockSetState(gst.StateNull)
		default:
			fmt.Println(msg)
		}
		return true
	})

	_ = pipeline.SetState(gst.StatePlaying)
}
