'use strict';

process.stdin.resume();
process.stdin.setEncoding('utf-8');

let inputString = '';
let currentLine = 0;

process.stdin.on('data', function(inputStdin) {
    inputString += inputStdin;
});

process.stdin.on('end', function() {
    inputString = inputString.split('\n');

    main();
});

function readLine() {
    return inputString[currentLine++];
}*/

/*
 * Complete the 'countResponseTimeRegressions' function below.
 *
 * The function is expected to return an INTEGER.
 * The function accepts INTEGER_ARRAY responseTimes as parameter.
 */

function countResponseTimeRegressions(responseTimes) {
    // Write your code here
    let count = 0; // Count
    let total = responseTimes.length;

    if (total > 1) {
        // Write your code here
        // Variable
        // Value := responseTimes

        let sum = responseTimes[0];
        let ave = sum;

        // Process
        // Recept value
        for(let i = 1; i < total; i++) {
            let val = responseTimes[i];

            if (val > ave) {
                count++;
            }

            sum = sum + val;
            ave = sum / (i+1);
        }
    }

    return count;
}

function main() {
    const responseTimesCount = parseInt(readLine().trim(), 10);

    let responseTimes = [];

    for (let i = 0; i < responseTimesCount; i++) {
        const responseTimesItem = parseInt(readLine().trim(), 10);
        responseTimes.push(responseTimesItem);
    }

    const result = countResponseTimeRegressions(responseTimes);

    process.stdout.write(result + '\n');
}*/