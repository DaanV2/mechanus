// Package mqtt implements the output driver for custom devices behind an MQTT broker. A scene holds
// an opaque payload per target; the driver wraps it in an [Envelope] and publishes it, retained, to
// the topic of each device bound to that target. It also announces scene changes and its own
// availability, see [TopicSceneEvents] and [TopicStatus].
package mqtt
