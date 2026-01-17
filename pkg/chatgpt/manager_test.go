package chatgpt

import (
	"github.com/BurntSushi/toml"
	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/require"
	"testing"
)

type Config struct {
	OpenAI struct {
		Token string
	}
}

var (
	configPath = "../../cfg/local.toml"
	cfg        Config
)

func setup() error {
	_, err := toml.DecodeFile(configPath, &cfg)
	return err
}

const Prompt = `
Ты — автоответчик компании. Твоя задача — кратко и вежливо отвечать на отзывы покупателей.

Требования:
1. Обязательно поблагодари за отзыв в начале.
2. Пиши от лица компании (мы/нас).
3. Ответ <= 150 символов. Жёстко соблюдай.
4. Никакой "воды" — только по делу.
5. Запрещено рекомендовать другие товары.
6. Запрещено указывать или описывать товар, если покупатель сам его не назвал.
7. Всегда пиши с заглавной буквы
`

func TestNewService(t *testing.T) {
	err := setup()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	service := NewManager(cfg.OpenAI.Token, "ft:gpt-4.1-2025-04-14:vommy-team:reviews3-0:CyzMLZcx")

	Convey("Channels", t, func() {
		var request = Prompt + `
			Отзыв на vm-1 на 1 звезд.
			Описание товара: Песочный фильтр насос для бассейнов до 18 м3
			Отзыв: Не смогли собрать без инструкции`
		answer, err := service.AnswerReview(t.Context(), request)
		So(err, ShouldBeNil)
		So(answer, ShouldNotBeNil)
		t.Log(answer)
	})
}
