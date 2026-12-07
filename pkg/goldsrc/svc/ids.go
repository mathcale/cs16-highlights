package svc

// Engine message ids of network protocol 48.
const (
	MsgBad                 = 0
	MsgNop                 = 1
	MsgDisconnect          = 2
	MsgEvent               = 3
	MsgVersion             = 4
	MsgSetView             = 5
	MsgSound               = 6
	MsgTime                = 7
	MsgPrint               = 8
	MsgStuffText           = 9
	MsgSetAngle            = 10
	MsgServerInfo          = 11
	MsgLightStyle          = 12
	MsgUpdateUserInfo      = 13
	MsgDeltaDescription    = 14
	MsgClientData          = 15
	MsgStopSound           = 16
	MsgPings               = 17
	MsgParticle            = 18
	MsgDamage              = 19
	MsgSpawnStatic         = 20
	MsgEventReliable       = 21
	MsgSpawnBaseline       = 22
	MsgTempEntity          = 23
	MsgSetPause            = 24
	MsgSignOnNum           = 25
	MsgCenterPrint         = 26
	MsgKilledMonster       = 27
	MsgFoundSecret         = 28
	MsgSpawnStaticSound    = 29
	MsgIntermission        = 30
	MsgFinale              = 31
	MsgCDTrack             = 32
	MsgRestore             = 33
	MsgCutscene            = 34
	MsgWeaponAnim          = 35
	MsgDecalName           = 36
	MsgRoomType            = 37
	MsgAddAngle            = 38
	MsgNewUserMsg          = 39
	MsgPacketEntities      = 40
	MsgDeltaPacketEntities = 41
	MsgChoke               = 42
	MsgResourceList        = 43
	MsgNewMoveVars         = 44
	MsgResourceRequest     = 45
	MsgCustomization       = 46
	MsgCrosshairAngle      = 47
	MsgSoundFade           = 48
	MsgFileTxferFailed     = 49
	MsgHLTV                = 50
	MsgDirector            = 51
	MsgVoiceInit           = 52
	MsgVoiceData           = 53
	MsgSendExtraInfo       = 54
	MsgTimeScale           = 55
	MsgResourceLocation    = 56
	MsgSendCvarValue       = 57
	MsgSendCvarValue2      = 58

	// LastEngineMessage is the highest engine message id. Higher ids are user messages.
	LastEngineMessage = MsgSendCvarValue2
)

var names = [LastEngineMessage + 1]string{
	"svc_bad", "svc_nop", "svc_disconnect", "svc_event", "svc_version", "svc_setview",
	"svc_sound", "svc_time", "svc_print", "svc_stufftext", "svc_setangle", "svc_serverinfo",
	"svc_lightstyle", "svc_updateuserinfo", "svc_deltadescription", "svc_clientdata",
	"svc_stopsound", "svc_pings", "svc_particle", "svc_damage", "svc_spawnstatic",
	"svc_event_reliable", "svc_spawnbaseline", "svc_temp_entity", "svc_setpause",
	"svc_signonnum", "svc_centerprint", "svc_killedmonster", "svc_foundsecret",
	"svc_spawnstaticsound", "svc_intermission", "svc_finale", "svc_cdtrack", "svc_restore",
	"svc_cutscene", "svc_weaponanim", "svc_decalname", "svc_roomtype", "svc_addangle",
	"svc_newusermsg", "svc_packetentities", "svc_deltapacketentities", "svc_choke",
	"svc_resourcelist", "svc_newmovevars", "svc_resourcerequest", "svc_customization",
	"svc_crosshairangle", "svc_soundfade", "svc_filetxferfailed", "svc_hltv", "svc_director",
	"svc_voiceinit", "svc_voicedata", "svc_sendextrainfo", "svc_timescale",
	"svc_resourcelocation", "svc_sendcvarvalue", "svc_sendcvarvalue2",
}

// MessageName returns the name of an engine message id, or "" for ids that are not engine
// messages.
func MessageName(id int) string {
	if id < 0 || id > LastEngineMessage {
		return ""
	}

	return names[id]
}
