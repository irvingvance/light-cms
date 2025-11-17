package main

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
	sqlmodel "github.com/irvingvance/diploma/project/pkg/sql"
	"github.com/microcosm-cc/bluemonday"
)

const articlesOnPage int = 6

// This function parses post from for editing or adding articles
func (a *app) parseForm(r *http.Request, newArticle bool) (*sqlmodel.Card, error) {
	header, content := r.FormValue("header"), r.FormValue("content")
	if header == "" {
		return nil, appErrMissingFormValues{"header"}
	}
	if content == "" {
		return nil, appErrMissingFormValues{"content"}
	}

	rawid := r.FormValue("id")
	id, err := a.getInt(rawid)
	if err != nil && !newArticle {
		return nil, appErrBadIntQuery{rawid}
	}
	imgPath, err := saveFile(a.filemtx, r)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			if newArticle {
				return nil, appErrMissingFormValues{"file"}
			}
			card, err := a.model.QueryArticle(id)
			if err != nil {
				return nil, err
			}
			imgPath = card.ImgPath
		} else {
			return nil, err
		}
	}
	var freq *sqlmodel.Card
	if newArticle {
		freq = &sqlmodel.Card{
			ImgPath: imgPath,
			Header:  header,
			Content: template.HTML(content),
		}
	} else {
		freq = &sqlmodel.Card{
			ID:      id,
			ImgPath: imgPath,
			Header:  header,
			Content: template.HTML(content),
		}
	}
	return freq, nil
}

func parseToHTML(md string) string {
	// create markdown parser with extensions
	extensions := parser.CommonExtensions | parser.HardLineBreak
	p := parser.NewWithExtensions(extensions)
	doc := p.Parse([]byte(md))

	// create HTML renderer with extensions
	//htmlFlags := html.CommonFlags | html.HrefTargetBlank | html.SkipHTML
	htmlFlags := html.SkipHTML
	opts := html.RendererOptions{Flags: htmlFlags}
	renderer := html.NewRenderer(opts)
	out := markdown.Render(doc, renderer)

	//Preventing XSS attack
	filtredOutput := string(bluemonday.UGCPolicy().SanitizeBytes(out))
	return filtredOutput
}

func (a *app) genPage(PageValue string) (*allpage, error) {
	pages, err := a.pageCount()
	if err != nil {
		return nil, err
	}

	//СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ
	//СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ
	//СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ
	//СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ //СМЕРТЬ

	pageNum, err := strconv.Atoi(PageValue)
	if err != nil || pageNum < 1 {
		pageNum = 1
	}
	offset := (pageNum - 1) * articlesOnPage

	cards, err := a.model.GetLatestArticles(offset, articlesOnPage)
	if err != nil {
		return nil, err
	}

	return &allpage{
		Content: cards,
		Pages:   pages,
	}, nil
}

func (a *app) pageCount() ([]int, error) {
	pages := make([]int, 0)
	rows, err := a.model.GetCountOfRows()
	if err != nil {
		return nil, err
	}
	p := 0
	for i := 0; i < rows; i += articlesOnPage {
		p++
		pages = append(pages, p)
	}
	return pages, nil
}

func (a *app) getInt(formValue string) (int, error) {
	integer, err := strconv.Atoi(formValue)
	if err != nil || integer < 1 {
		return 0, appErrBadIntQuery{formValue}
	}
	return integer, nil
}
