package config

// CompressType mirrors metagpt.configs.compress_msg_config.CompressType.
type CompressType string

const (
	NO_COMPRESS           CompressType = "no_compress"
	PRE_CUT_BY_MSG        CompressType = "pre_cut_by_msg"
	PRE_CUT_BY_TOKEN      CompressType = "pre_cut_by_token"
	POST_CUT_BY_MSG       CompressType = "post_cut_by_msg"
	POST_CUT_BY_TOKEN     CompressType = "post_cut_by_token"
	PRE_CUT_BY_MSG_THEN_W CompressType = "pre_cut_by_msg_then_word"
)

func (c CompressType) IsCompress() bool { return c != NO_COMPRESS }
