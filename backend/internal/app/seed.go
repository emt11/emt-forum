package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/emt11/emt-forum/backend/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Sample content is installed exactly once. Demo authors have no credentials.
func (a *App) Seed(ctx context.Context) error {
	return a.DB.Transaction(func(tx *gorm.DB) error {
		r := tx.Exec("INSERT INTO site_flags(name,value) VALUES('examples','v1') ON CONFLICT DO NOTHING")
		if r.Error != nil || r.RowsAffected == 0 {
			return r.Error
		}
		now := time.Now()
		var people []model.User
		for i, name := range []string{"小满", "青叶", "林野", "柚子汽水"} {
			u := model.User{Username: fmt.Sprintf("demo_%d", i), DisplayName: name, Avatar: fmt.Sprintf("/art/avatar-%d.webp", i), Role: "demo", Bio: []string{"收集晴天，也收集雨天。", "在文字冒险里旅行，偶尔写点通关感想。", "学习场景美术，记录每次练习。", "读书，晒太阳，整理书桌。"}[i], Settings: map[string]any{}}
			if e := tx.Create(&u).Error; e != nil {
				return e
			}
			people = append(people, u)
		}
		entries := []struct {
			who, minutes                            int
			category, title, summary, art, tags, md string
			views                                   int64
		}{
			{1, 24, "games", "《潮汐来信》通关手记：错过末班车的那天", "片尾曲放完，我又读了一遍那个没有选项的存档。", "ride", "Galgame,夏日,通关手记", `![海边列车的夕阳](images/ride.webp)

## 车窗外的七分钟

片尾曲放完，我又读了一遍那个没有选项的存档。

她赶上了末班车，我留在站台。原以为镜头会跟着我往家走，画面却切进了车厢。
电线杆一根根掠过车窗。整整七分钟，我的手指都搭在空格键上，等她说点什么。

## 再读一次存档

第二遍，我把手挪开了。快到站时，才发现车轮声里还藏着一段很轻的哼唱。
我跟着哼了两句，是片头曲。开头那几小节我平时总跳过，难怪第一遍没听出来。

:::spoiler 关于结局
直到第二年夏天，站台那封没署名的信才有了下文。信的背面是两张车票，一张去程，一张返程。
:::`, 1842},
			{2, 60, "notes", "UE5 场景笔记 03｜雨后石板路的材质练习", "试了三种粗糙度贴图，终于让积水只留在石缝和低洼处。", "alley", "UE5,场景美术,材质", `## 把雨水留在低处

先用高度图找出石缝，再用遮罩混合干湿两种材质。

![雨后的小巷](images/alley.webp)

## 调整粗糙度

- 干燥石板：` + "\u00600.72\u0060" + `
- 积水区域：` + "\u00600.08\u0060" + `

> 把镜头放低，看看窗里的灯光落在了哪里。`, 1064},
			{3, 180, "life", "整理了半年的 Markdown 笔记，我只留了三个文件夹", "把目录简化成收件箱、项目和归档，找东西反倒快了。", "desk", "Markdown,书桌,笔记", `![窗边的书桌](images/desk.webp)

## 一点小改变

以前每记一条东西，我都为它应该放哪里犯难。现在，刚记下的内容一律先进收件箱，等周末再整理。

| 目录 | 放什么 |
| --- | --- |
| 收件箱 | 刚记的灵感、链接和待整理的截图 |
| 项目 | 一篇长文或一门课正在用的材料 |
| 归档 | 已经写完的文档和相关配图 |

## 周末再收拾

不确定下周还会不会用到的笔记，我会加个标签。文件夹只标记进度，主题交给标签。`, 817},
			{0, 240, "galgame", "求推荐适合夏天玩的日常系 Galgame", "想找一部能听见蝉鸣和电车声的作品，大家最近都在玩什么？", "", "Galgame,夏日", `## 给暑假的清单

想找一部能听见蝉鸣和电车声的作品，最好有一段去海边的旅程。短篇也好，长篇也好，都欢迎在评论里分享。

- [x] 留出一个空闲的下午
- [ ] 选好下一部游戏`, 504},
			{1, 1490, "life", "晒一晒大家最近在用的桌面壁纸吧", "夏天换成了海边小站，夜里窗户会亮起来。", "night", "桌面,壁纸", `![海风站的夜景](images/night.webp)

最近最喜欢这个角落。夜里的月光正好落在渔船旁边，站台上还有半盏灯。`, 398},
			{2, 1700, "tech", "如何管理笔记里的图片？", "把图片和文档放在一起，搬家时就不必挨个改链接。", "", "Markdown,教程", `## 一篇笔记，一个目录

把配图放进同级的 images 目录，在文章里用相对地址引用。上传时可以将文档与图片一起选中，也可以直接导入 ZIP。

## 离线阅读

从文章左侧选择「下载 MD + 图片」，解压后打开 Markdown 文件即可。`, 362},
			{3, 1890, "lounge", "那些舍不得跳过的片尾曲", "按下播放键，记忆里的那个夏天就又回来了。", "", "音乐,闲聊", "你会专门收藏游戏的片尾曲吗？有一次我为了听完一首曲子，连通关名单里的特别鸣谢都仔细看了一遍。", 284},
			{0, 2000, "guides", "如何导入带图片的 Markdown 笔记", "导入、粘贴图片和离线下载的简明说明。", "", "Markdown,新手", "## 导入\n\n登录后，在首页点击「导入 MD」。选中一份 Markdown 文档和它的配图，或上传打包后的 ZIP。\n\n## 编写\n\n直接粘贴剪贴板中的截图，图片会进入附件列表。\n\n## 下载\n\n选择「下载 MD + 图片」，解压后可离线阅读。", 218},
		}
		posts := []model.Post{}
		for i, v := range entries {
			published := now.Add(-time.Duration(v.minutes) * time.Minute)
			p := model.Post{AuthorID: people[v.who].ID, CreatedAt: published, UpdatedAt: published, PublishedAt: &published, Views: v.views, Revision: 1, Featured: i == 0 || i == 1 || i == 5,
				Document: model.Document{Title: v.title, Category: v.category, Content: v.md, Status: "public", Summary: v.summary, Attachments: []model.Ref{}, Tags: strings.Split(v.tags, ","), Readers: []string{}}}
			if v.art != "" {
				name := v.art + ".webp"
				f, err := os.Open(filepath.Join(a.Config.AssetDir, name))
				if err != nil {
					return err
				}
				stat, err := f.Stat()
				if err != nil {
					f.Close()
					return err
				}
				m := model.Media{ID: uuid.NewString(), OwnerID: p.AuthorID, Name: name, Mime: "image/webp", Kind: "image", State: "ready", Size: stat.Size()}
				err = a.Files.Put(ctx, m.ID, f, m.Size, m.Mime)
				f.Close()
				if err != nil {
					return err
				}
				if err = tx.Create(&m).Error; err != nil {
					return err
				}
				p.Attachments = []model.Ref{{ID: m.ID, Path: "images/" + name, Mime: m.Mime, Size: m.Size}}
			}
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
			posts = append(posts, p)
		}
		var parent int64
		for n, c := range []struct {
			post, who, mins int
			body            string
		}{
			{0, 3, 16, "我在这里停了很久，连车轮压过铁轨的声音都舍不得跳。"},
			{0, 1, 12, "我也是。后来还特地存了一份，想听的时候就回来坐一站。"},
			{0, 2, 8, "刚到第二章，先收藏，打完再来看结局那段！"},
			{1, 0, 52, "原来石缝和路面的粗糙度可以分开调，回去也试试。"},
			{2, 2, 95, "我现在也把草稿都扔进收件箱，周末再归档。"},
			{3, 1, 160, "喜欢安静日常的话，可以试试《夏日口袋》。"},
			{3, 3, 130, "同样在找夏天适合的短篇！"},
			{4, 0, 200, "我正在用黄昏的教室！"},
		} {
			row := model.Comment{PostID: posts[c.post].ID, AuthorID: people[c.who].ID, Body: c.body, CreatedAt: now.Add(-time.Duration(c.mins) * time.Minute)}
			if n == 1 {
				row.ParentID = &parent
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			if n == 0 {
				parent = row.ID
			}
		}
		for i, p := range posts {
			for j, u := range people {
				if u.ID == p.AuthorID {
					continue
				}
				if (i+j)%3 != 1 {
					if e := tx.Create(&model.Interaction{UserID: u.ID, Target: p.ID, Kind: "like"}).Error; e != nil {
						return e
					}
				}
				if j == 0 || j == 2 {
					if e := tx.Create(&model.Interaction{UserID: u.ID, Target: p.ID, Kind: "bookmark"}).Error; e != nil {
						return e
					}
				}
			}
		}
		return tx.Create(&model.Interaction{UserID: people[0].ID, Kind: "cheer", Target: parent}).Error
	})
}
