## Proyecto Sistema de control escolar en golang
Para poder utilizarlo de la forma correcta, lo primero que tienes que hacer es extraer el respositorio en un archivo de tipo ZIP, al hacerlo escoge dentro de tu equipo; el lugar donde quieres que sea ejecutado y posteriormente abrirlo en un editor de texto, de ser posible en Visual Code.

Para iniciar su ejecución, utiliza la terminal que está integrada para la carpeta cmd, si no sabes como activarla, se activa haciendo clic derecho sobre la carpeta y seleccionando "abrir en terminal integrado", al hacerlo escribe y ejecuta el comando "go run main.go" para que así se ejecute la API en el puerto 5050, en caso de no tener una base de datos creadam al ejecutar el comando, la base de creará de manera automática.

Ejemplos de peticiones en Postman :

Para estudiantes: 
    Meotodo post: http://localhost:5050/students     (Agregar un nuevo estudiante)
    {
    "Name"  :"ximena ",
	"Group" :"10",
	"Email" :"ximenatalabis@gmail.com"
    }
    Meotodo get: http://localhost:5050/students     (obtener la información de todos los estudiantes)
    Meotodo get: http://localhost:5050/students/3   (obtener la informacion del estudiante con el id 1) 
    Meotodo put: http://localhost:5050/students/2   (actualizar la informacion del estudiante con el id 2 a el nuevo json ingresado)
    {
    "Name"  :"melissa",
	"Group" :"15",
	"Email" :"melissa@gmail.com"
    } 
    Meotodo delete: http://localhost:5050/students/3 (elimiar a el estudiante con el id 4)

Para Materias: 
    Meotodo put: http://localhost:5050/subjects   (Agrega una materia)
    {
    "Name" :"Introducción a la Programación"
    }
    Meotodo get: http://localhost:5050/subjects/5  (obtener los datos de la materia con el id 5)
    Meotodo put: http://localhost:5050/subjects/4   (actualizar el nombre de la materia en el id 4)
    {
    "Name" :"Etica y Legislación"
    }
    Meotodo delete: http://localhost:5050/grades/1  (eliminar la materia con el id 1)

Para Calificaciones: 
    Meotodo post: http://localhost:5050/grades  (Ingresa una calificacion)
    {
    ""Student_ID" :2,
	"Subject_ID" :6,
	"Grade": 7
    }
    Meotodo get: http://localhost:5050/grades/students/6 (obtener las calificaciones de el estudiante 6)
    Meotodo get: http://localhost:5050/grades/4/students/3 (obtener la calificacion de el estudiante con el id 3 en la materia con el id 4)
    Meotodo put: http://localhost:5050/grades/1 (actualizar las calificaciones con el id 1)
    {
    ""Student_ID" :3,
	"Subject_ID" :4,
	"Grade": 3
    }
    Meotodo delete: http://localhost:5050/grades/3 (eliminar las calificaciones con el id 3)

