## Proyecto Sistema de control escolar en golang
Para su intalacion y correcto funcionamiento extraer el repositorio en un archivo zip, extraerlo en el equipo donde se desea que sea ejecutado y abrirlo en un editor de texto, de preferencia en VS Code.
Para ejecucion usar la terminal integrada para la carpeta cmd (se activa haciendo clic derecho sobre la carpeta y seleccionando "abrir en terminal integrado") y ejecutar el comando "go run main.go" lo que ejecutara la API en el puerto 5050 y ademas en caso de no tener la base ya creada se creara automaticamente.

Ejemplos de peticiones en postman :

Para estudiantes: 
    Meotodo post: http://localhost:5050/students     (Agregar un nuevo estudiante)
    {
    "Name"  :"student 4",
	"Group" :"34",
	"Email" :"student4@gmail.com"
    }
    Meotodo get: http://localhost:5050/students     (obtener la informacion de todos los estudiantes)
    Meotodo get: http://localhost:5050/students/3   (obtener la informacion del estudiante con el id 3) 
    Meotodo put: http://localhost:5050/students/2   (actualizar la informacion del estudiante con el id 2 a el nuevo json ingresado)
    {
    "Name"  :"Daniel",
	"Group" :"3111",
	"Email" :"daniel@gmail.com"
    } 
    Meotodo delete: http://localhost:5050/students/3 (elimiar a el estudiante con el id 3)

Para Materias: 
    Meotodo put: http://localhost:5050/subjects   (Agrega una materia)
    {
    "Name" :"Fundamentos go"
    }
    Meotodo get: http://localhost:5050/subjects/2   (obtener los datos de la materia con el id 2)
    Meotodo put: http://localhost:5050/subjects/3   (actualizar el nombre de la materia en el id 3)
    {
    "Name" :"Contaduria"
    }
    Meotodo delete: http://localhost:5050/grades/1  (eliminar la materia con el id 1)

Para Calificaciones: 
    Meotodo post: http://localhost:5050/grades  (Ingresa una calificacion)
    {
    ""Student_ID" :4,
	"Subject_ID" :4,
	"Grade": 8
    }
    Meotodo get: http://localhost:5050/grades/students/1  (obtener las calificaciones de el estudiante 1)
    Meotodo get: http://localhost:5050/grades/2/students/1 (obtener la calificacion de el estudiante con el id 1 en la materia con el id 2)
    Meotodo put: http://localhost:5050/grades/2  (actualizar las calificaciones con el id 2)
    {
    ""Student_ID" :1,
	"Subject_ID" :1,
	"Grade": 5
    }
    Meotodo delete: http://localhost:5050/grades/3 (eliminar las calificaciones con el id 3)

