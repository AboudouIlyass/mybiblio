package biblio

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

// renders an HTML page with data.
// Shows error page if rendering fails.
func (a *Helpers) RenderPage(UrlPage string, RendredData any, w http.ResponseWriter) {
	var buf bytes.Buffer
	if err := a.RenderPageInsideBuffer(UrlPage, RendredData, &buf); err != nil {
		a.ErrorPage(w, http.StatusInternalServerError)
		return
	}
	w.Write(buf.Bytes())
}

// renders a template with data into a buffer.
// return err if parsing or execution fails.
func (a *Helpers) RenderPageInsideBuffer(UrlPage string, RendredData any, buf *bytes.Buffer) error {
	Templ, err := template.ParseFiles(UrlPage + ".html")
	if err != nil {
		return err
	}

	err = Templ.Execute(buf, RendredData)
	if err != nil {
		return err
	}
	return nil
}

// ErrorPage renders error page with the specified HTTP status code.
func (a *Helpers) ErrorPage(w http.ResponseWriter, status int) {
	msg := http.StatusText(status)

	if status == 404 {
		msg = "Page " + msg
	}

	tmp, err := template.New("error").Parse(ErrorHTML)
	if err != nil {
		http.Error(w, strconv.Itoa(status)+" "+msg, http.StatusInternalServerError)
		log.Println(err)
		return
	}

	var buf bytes.Buffer // Use a buffer to execute the template safely before writing to response
	errExec := tmp.Execute(&buf, Data{Error: msg, StatusE: strconv.Itoa(status)})
	if errExec != nil {
		a.InternalServerError(w)
		return
	}
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

// renders 500 Internal Server Error page with embedded HTML and CSS.
func (a *Helpers) InternalServerError(w http.ResponseWriter) {
	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte(`
		<!DOCTYPE html>
		<html lang="en">
		<head>
		    <meta charset="UTF-8">
		    <meta name="viewport" content="width=device-width, initial-scale=1.0">
		    <title></title>
		</head>

		 <style>
		        html,
		        body {
		            color: white;
		            font-family: Arial, Helvetica, sans-serif;
		            background-color: rgb(48, 47, 47);
		            height: 100vh;
		            display: flex;
		            justify-content: center;
		            align-items: center;
		            flex-direction: column;
		        }



		        .err {
		            color: red;
		            font-size: 40px;
		            font-weight: bold;
		            margin-bottom: 20px;
		        }
		    </style>
		<body>
		    <div class="err">500 Status Internal Server Error</div>
		</body>
		</html>`))
}

// contain the html error data
var ErrorHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>GT</title>
</head>

 <style>
        html,
        body {
            color: white;
            font-family: Arial, Helvetica, sans-serif;
            background-color: rgb(48, 47, 47);
            height: 100vh;
            display: flex;
            justify-content: center;
            align-items: center;
            flex-direction: column;
        }



        .err {
            color: red;
            font-size: 40px;
            font-weight: bold;
            margin-bottom: 20px;
        }
    </style>
<body>
    <div class="err">{{.StatusE}} {{.Error}}  </div>
</body>
</html>`
